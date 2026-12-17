package name

import (
	"path/filepath"
	"testing"
)

func TestWildTitle(t *testing.T) {
	movie, _, _, ok := Desired(FromPath(WildPath(filepath.Join("Movies", "What Time_ (2001).mkv"))), false)
	if !ok || !Same("What Time?", movie) || !Same("What Time_", movie) {
		t.Fatalf("movie %q ok=%v", movie, ok)
	}
	if Same("What Time", movie) || Same("Whut Time?", movie) {
		t.Fatalf("movie %q matched a different title", movie)
	}
	// Without a space, "_" is a word separator.
	sep, _, _, ok := Desired(FromPath(WildPath(filepath.Join("Movies", "What_Time.mkv"))), false)
	if !ok || sep != "What Time" {
		t.Fatalf("separator %q ok=%v", sep, ok)
	}
	p := WildPath(filepath.Join("TV", "Marvel_s Agents", "Season 1", "S01E02 - Who_s There_.mkv"))
	ep, _, _, ok := Desired(FromPath(p), true)
	if !ok || !Same("Marvel's Agents - S01E02 - Who's There?", ep) {
		t.Fatalf("series %q ok=%v", ep, ok)
	}
}

func fromGroups(groups []Group) Fields {
	return FromGroups(groups, false)
}

func TestMovieTitle(t *testing.T) {
	f := fromGroups([]Group{{
		Items: []Item{{Name: "TITLE", Value: "Flyboys"}},
	}})
	title, kind, _, ok := Desired(f, false)
	if !ok || kind != "movie" || title != "Flyboys" {
		t.Fatalf("got %q %s ok=%v", title, kind, ok)
	}
}

func TestMovieShowIsNotASeries(t *testing.T) {
	f := fromGroups([]Group{{
		Items: []Item{
			{Name: "SHOW", Value: "Hart's War"},
			{Name: "TITLE", Value: "Hart's War"},
		},
	}})
	title, kind, _, ok := Desired(f, false)
	if !ok || kind != "movie" || title != "Hart's War" || f.ShowIsTitle {
		t.Fatalf("got %q %s ok=%v showIsTitle=%v", title, kind, ok, f.ShowIsTitle)
	}
}

func TestShowIsTitleWithNumbers(t *testing.T) {
	groups := []Group{{
		Items: []Item{
			{Name: "SHOW", Value: "Cell"},
			{Name: "SEASON_NUMBER", Value: "1"},
			{Name: "EPISODE_ID", Value: "101"},
			{Name: "TITLE", Value: "Cell"},
		},
	}}
	path := FromPath("/movies/Horror/Cell (2016).mkv")

	// Without the option, the group is an episode and the result does not change.
	f := FromGroups(groups, false)
	if !f.ShowIsTitle {
		t.Fatal("ShowIsTitle is not set")
	}
	got := Merge(f, path)
	if _, kind, reason, ok := Desired(got, false); ok || kind != "series" || reason != "episode title is missing" {
		t.Fatalf("episode: %s %q ok=%v", kind, reason, ok)
	}
	if title, _, _, ok := Desired(got, true); !ok || title != "Cell - S01E101" {
		t.Fatalf("episode with -series: %q ok=%v", title, ok)
	}

	// With the option, the group is a movie.
	f = FromGroups(groups, true)
	if !f.ShowIsTitle {
		t.Fatal("ShowIsTitle is not set with the option")
	}
	got = Merge(f, path)
	for _, series := range []bool{false, true} {
		if title, kind, _, ok := Desired(got, series); !ok || kind != "movie" || title != "Cell" {
			t.Fatalf("movie series=%v: %q %s ok=%v", series, title, kind, ok)
		}
	}
}

func TestSeriesGroups(t *testing.T) {
	f := fromGroups([]Group{
		{Items: []Item{{Name: "TITLE", Value: "Andromeda"}}},
		{Items: []Item{{Name: "PART_NUMBER", Value: "1"}}},
		{Items: []Item{
			{Name: "SHOW", Value: "Andromeda"},
			{Name: "SEASON_NUMBER", Value: "1"},
			{Name: "EPISODE_ID", Value: "1"},
			{Name: "TITLE", Value: "Under the Night (1)"},
			{Name: "PART_NUMBER", Value: "1"},
		}},
	})
	title, kind, _, ok := Desired(f, false)
	if !ok || kind != "series" || title != "Under the Night (1)" {
		t.Fatalf("title only %q %s ok=%v", title, kind, ok)
	}
	title, kind, _, ok = Desired(f, true)
	want := "Andromeda - S01E01 - Under the Night (1)"
	if !ok || kind != "series" || title != want {
		t.Fatalf("got %q %s ok=%v", title, kind, ok)
	}
}

func TestPathFillsMissingNumbers(t *testing.T) {
	tags := fromGroups([]Group{
		{Items: []Item{{Name: "TITLE", Value: "Andromeda"}}},
		{Items: []Item{{Name: "TITLE", Value: "Under the Night"}}},
	})
	// The second group has only a title, so the numbers come from the path.
	tags.SeriesHint = true
	tags.Series = "Andromeda"
	tags.EpisodeTitle = "Under the Night"
	path := FromPath("/mnt/zulu/tv/andromeda/Season 01/Andromeda - S01E01 - Under the Night.mkv")
	got := Merge(tags, path)
	title, _, _, ok := Desired(got, true)
	if !ok || title != "Andromeda - S01E01 - Under the Night" {
		t.Fatalf("got %q ok=%v fields=%+v", title, ok, got)
	}
}

func TestEpisodePath(t *testing.T) {
	f := FromPath("/tv/andromeda/Season 01/Andromeda - S01E01 - Under the Night.mkv")
	title, kind, _, ok := Desired(f, true)
	if !ok || kind != "series" || title != "Andromeda - S01E01 - Under the Night" {
		t.Fatalf("got %q %s ok=%v fields=%+v", title, kind, ok, f)
	}
}

func TestEpisodePartStays(t *testing.T) {
	f := fromGroups([]Group{
		{Items: []Item{{Name: "TITLE", Value: "Andromeda"}}},
		{Items: []Item{{Name: "PART_NUMBER", Value: "5"}}},
		{Items: []Item{
			{Name: "SEASON_NUMBER", Value: "5"},
			{Name: "EPISODE_ID", Value: "1"},
			{Name: "TITLE", Value: "The Weight (1)"},
		}},
	})
	title, _, _, ok := Desired(f, false)
	if !ok || title != "The Weight (1)" {
		t.Fatalf("title only %q ok=%v", title, ok)
	}
	title, _, _, ok = Desired(f, true)
	if !ok || title != "Andromeda - S05E01 - The Weight (1)" {
		t.Fatalf("series title %q ok=%v", title, ok)
	}
	both := fromGroups([]Group{{
		Items: []Item{{Name: "TITLE", Value: "The Weight (1) (2005)"}},
	}})
	title, _, _, ok = Desired(both, false)
	if !ok || title != "The Weight (1)" {
		t.Fatalf("year after part %q ok=%v", title, ok)
	}
}

func TestMoviePath(t *testing.T) {
	f := FromPath("/movies/war/Flyboys (2006).mkv")
	title, kind, _, ok := Desired(f, false)
	if !ok || kind != "movie" || title != "Flyboys" {
		t.Fatalf("got %q %s ok=%v", title, kind, ok)
	}
}

func TestMovieYearRemoved(t *testing.T) {
	f := fromGroups([]Group{{
		Items: []Item{{Name: "TITLE", Value: "A View to a Kill (1985)"}},
	}})
	title, kind, _, ok := Desired(f, false)
	if !ok || kind != "movie" || title != "A View to a Kill" {
		t.Fatalf("tag title %q %s ok=%v", title, kind, ok)
	}
	path := FromPath("/movies/Action/007/A View to a Kill (1985).mkv")
	title, kind, _, ok = Desired(path, false)
	if !ok || kind != "movie" || title != "A View to a Kill" {
		t.Fatalf("path title %q %s ok=%v", title, kind, ok)
	}
	kept := fromGroups([]Group{{
		Items: []Item{{Name: "TITLE", Value: "1917"}},
	}})
	title, _, _, ok = Desired(kept, false)
	if !ok || title != "1917" {
		t.Fatalf("kept %q ok=%v", title, ok)
	}
}

func TestReleaseName(t *testing.T) {
	f := FromPath("/tv/andromeda/Season 02/Andromeda.S02E01.The.Widening.Gyre.1080p.WEB.x264-GROUP.mkv")
	title, kind, _, ok := Desired(f, true)
	if !ok || kind != "series" || title != "Andromeda - S02E01 - The Widening Gyre" {
		t.Fatalf("got %q %s ok=%v fields=%+v", title, kind, ok, f)
	}
}
