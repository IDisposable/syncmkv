package batch

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/gravity-zero/mkvgo/matroska"
)

// testdata/episode.mkv has tags at levels 70 (show), 60 (season) and 50 (episode).
// Level 50 is the default, so the file does not store it.
// A write must keep each level, or players read all tags as level 50.
func TestWriteKeepsTagLevels(t *testing.T) {
	ctx := context.Background()
	writes := map[string]func(path string, src *matroska.Container) error{
		"in place": func(path string, src *matroska.Container) error {
			return matroska.EditInPlace(ctx, path, editor(src, "New Title"))
		},
		"rewrite": func(path string, src *matroska.Container) error {
			return rewrite(ctx, path, src, "New Title")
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
