package batch

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/gravity-zero/mkvgo/matroska"

	"syncmkv/internal/name"
)

// testdata/episode.mkv has tags at levels 70 (show), 60 (season), and 50 (episode).
// Level 50 is the default, so the file does not store it.
// A write must keep each level, or players read all tags as level 50.
func TestWriteKeepsTagLevels(t *testing.T) {
	ctx := context.Background()
	writes := map[string]func(path string, src *matroska.Container) error{
		"in place": func(path string, src *matroska.Container) error {
			return matroska.EditInPlace(ctx, path, editor(src, edit{title: "New Title"}))
		},
		"rewrite": func(path string, src *matroska.Container) error {
			return rewrite(ctx, path, src, edit{title: "New Title"})
		},
	}
	for name, write := range writes {
		t.Run(name, func(t *testing.T) {
			path := copyFixture(t, "episode.mkv")
			src := openTags(t, path)
			want := levels(src.Tags)
			if !slices.Contains(want, 70) || !slices.Contains(want, 60) {
				t.Fatalf("fixture levels %v, want 70 and 60", want)
			}
			if err := write(path, src); err != nil {
				t.Fatal(err)
			}
			got := openTags(t, path)
			if got.Info.Title != "New Title" {
				t.Fatalf("title %q", got.Info.Title)
			}
			if have := levels(got.Tags); !slices.Equal(have, want) {
				t.Fatalf("levels %v want %v", have, want)
			}
		})
	}
}

// TestMarkAddsContentType: -e -mark adds CONTENT_TYPE "TV Show" to the episode tag,
// keeps the other tags and their levels, and a later run with no option reads it.
func TestMarkAddsContentType(t *testing.T) {
	ctx := context.Background()
	path := copyFixture(t, "episode.mkv")
	before := openTags(t, path)
	res, err := File(ctx, path, fileOpts{apply: true, rewrite: true, kind: name.KindEpisode, mark: true})
	if err != nil || res.Action != ActChange || res.Mark != name.ContentEpisode {
		t.Fatalf("mark: %+v %v", res, err)
	}
	after := openTags(t, path)
	if have, want := levels(after.Tags), levels(before.Tags); !slices.Equal(have, want) {
		t.Fatalf("levels %v want %v", have, want)
	}
	var found int
	for _, tag := range after.Tags {
		for _, s := range tag.SimpleTags {
			if s.Name == "CONTENT_TYPE" {
				found++
				if s.Value != name.ContentEpisode || tag.TargetTypeValue > 50 || !tag.FileLevel() {
					t.Errorf("CONTENT_TYPE %q on level %d", s.Value, tag.TargetTypeValue)
				}
			}
		}
	}
	if found != 1 {
		t.Fatalf("%d CONTENT_TYPE tags", found)
	}
	if n, m := tagCount(after.Tags), tagCount(before.Tags); n != m+1 {
		t.Fatalf("%d simple tags, want %d", n, m+1)
	}

	again, err := File(ctx, path, fileOpts{})
	if err != nil || again.Action != ActSame || len(again.Notes) != 0 || again.New != "Under the Night" {
		t.Fatalf("second run: %+v %v", again, err)
	}
	// A different kind does not replace the tag.
	other, err := File(ctx, path, fileOpts{kind: name.KindMovie, mark: true})
	if err != nil || other.Mark != "" || len(other.Notes) == 0 {
		t.Fatalf("movie over TV Show: %+v %v", other, err)
	}
}

func TestWithContentType(t *testing.T) {
	track := matroska.Tag{TargetID: 7, SimpleTags: []matroska.SimpleTag{{Name: "BPS", Value: "1"}}}
	show := matroska.Tag{TargetTypeValue: 70, SimpleTags: []matroska.SimpleTag{{Name: "TITLE", Value: "S"}}}
	movie := matroska.Tag{SimpleTags: []matroska.SimpleTag{{Name: "TITLE", Value: "M"}}}

	src := []matroska.Tag{track, show, movie}
	got := withContentType(src, name.ContentMovie, "MOVIE")
	if len(got) != 3 || len(got[2].SimpleTags) != 2 || got[2].SimpleTags[1].Value != name.ContentMovie {
		t.Fatalf("got %+v", got)
	}
	if len(src[2].SimpleTags) != 1 {
		t.Fatal("the source tags changed")
	}
	got = withContentType([]matroska.Tag{track, show}, name.ContentMovie, "MOVIE")
	if len(got) != 3 || got[2].TargetTypeValue != 50 || got[2].TargetType != "MOVIE" || got[2].SimpleTags[0].Name != "CONTENT_TYPE" {
		t.Fatalf("new tag %+v", got)
	}
}

func tagCount(tags []matroska.Tag) int {
	n := 0
	for _, tag := range tags {
		n += len(tag.SimpleTags)
	}
	return n
}

func copyFixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func openTags(t *testing.T, path string) *matroska.Container {
	t.Helper()
	c, err := matroska.OpenMeta(context.Background(), path, matroska.WithTags(), matroska.WithChapters(), matroska.WithoutAttachmentData())
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func levels(tags []matroska.Tag) []uint64 {
	out := make([]uint64, 0, len(tags))
	for _, tag := range tags {
		out = append(out, tag.TargetTypeValue)
	}
	return out
}
