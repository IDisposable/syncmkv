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
	return FromGroups(groups, KindAuto)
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

	// Auto: the group is an episode, and the episode title that is the same as the show is left out.
	f := FromGroups(groups, KindAuto)
	if !f.ShowIsTitle || !f.TitleIsShow {
		t.Fatalf("showIsTitle=%v titleIsShow=%v", f.ShowIsTitle, f.TitleIsShow)
	}
	got := Merge(f, path)
	if _, kind, reason, ok := Desired(got, false); ok || kind != "series" || reason != "episode title is missing" {
		t.Fatalf("auto: %s %q ok=%v", kind, reason, ok)
	}
	if title, _, _, ok := Desired(got, true); !ok || title != "Cell - S01E101" {
		t.Fatalf("auto with -series: %q ok=%v", title, ok)
	}

	// Movie: the group is a movie.
	f = FromGroups(groups, KindMovie)
	if !f.ShowIsTitle {
		t.Fatal("movie: ShowIsTitle is not set")
	}
	got = Merge(f, path)
	for _, series := range []bool{false, true} {
		if title, kind, _, ok := Desired(got, series); !ok || kind != "movie" || title != "Cell" {
			t.Fatalf("movie series=%v: %q %s ok=%v", series, title, kind, ok)
		}
	}

	// Episode: the group is an episode, and its title is kept.
	f = FromGroups(groups, KindEpisode)
	if !f.ShowIsTitle {
		t.Fatal("episode: ShowIsTitle is not set")
	}
	got = Merge(f, path)
	if title, kind, _, ok := Desired(got, false); !ok || kind != "series" || title != "Cell" {
		t.Fatalf("episode: %q %s ok=%v", title, kind, ok)
	}
	if title, _, _, ok := Desired(got, true); !ok || title != "Cell - S01E101 - Cell" {
		t.Fatalf("episode with -series: %q ok=%v", title, ok)
	}
}

func TestEpisodeTitleIsShow(t *testing.T) {
	groups := []Group{
		{Items: []Item{{Name: "TITLE", Value: "Lost"}}},
		{Items: []Item{
			{Name: "SEASON_NUMBER", Value: "1"},
			{Name: "EPISODE_ID", Value: "4"},
			{Name: "TITLE", Value: "Lost"},
		}},
	}
	f := FromGroups(groups, KindAuto)
	if f.ShowIsTitle || !f.TitleIsShow {
		t.Fatalf("auto: showIsTitle=%v titleIsShow=%v", f.ShowIsTitle, f.TitleIsShow)
	}
	if title, _, _, ok := Desired(f, true); !ok || title != "Lost - S01E04" {
		t.Fatalf("auto: %q ok=%v", title, ok)
	}
	// A trusted movie ignores the season and episode numbers.
	if m := FromGroups(groups, KindMovie); m.SeriesHint || m.MovieTitle != "Lost" {
		t.Fatalf("movie: %+v", m)
	}
	f = FromGroups(groups, KindEpisode)
	if title, _, _, ok := Desired(f, true); !ok || title != "Lost - S01E04 - Lost" {
		t.Fatalf("episode: %q ok=%v", title, ok)
	}
	if title, _, _, ok := Desired(f, false); !ok || title != "Lost" {
		t.Fatalf("episode title only: %q ok=%v", title, ok)
	}
}

func TestMovieUsesTheMovieLevel(t *testing.T) {
	groups := []Group{
		{Level: 70, Items: []Item{{Name: "TITLE", Value: "Highlander Collection"}}},
		{Level: 50, Items: []Item{{Name: "TITLE", Value: "Highlander: The Source"}}},
		{Items: []Item{{Name: "PART_NUMBER", Value: "5"}}},
	}
	if auto := FromGroups(groups, KindAuto); !auto.SeriesHint {
		t.Fatalf("auto is not a series: %+v", auto)
	}
	f := FromGroups(groups, KindMovie)
	title, kind, _, ok := Desired(Merge(f, MovieFromPath("/movies/Highlander - The Source (2007).mkv")), true)
	if !ok || kind != "movie" || title != "Highlander: The Source" {
		t.Fatalf("got %q %s ok=%v", title, kind, ok)
	}
}

func TestEpisodeTakesNumbersFromThePath(t *testing.T) {
	// One title at the default level is the episode title. The path gives the show and the numbers.
	groups := []Group{{Items: []Item{{Name: "TITLE", Value: "Pilot"}}}}
	path := FromPath("/tv/The Show/Season 01/S01E01.mkv")
	if title, kind, _, ok := Desired(Merge(FromGroups(groups, KindAuto), path), true); !ok || kind != "movie" || title != "Pilot" {
		t.Fatalf("auto: %q %s ok=%v", title, kind, ok)
	}
	got := Assume(Merge(FromGroups(groups, KindEpisode), path), KindEpisode)
	if title, kind, _, ok := Desired(got, true); !ok || kind != "series" || title != "The Show - S01E01 - Pilot" {
		t.Fatalf("episode: %q %s ok=%v", title, kind, ok)
	}
	// No tags and a movie-like path: the name is the episode title.
	got = Assume(Merge(FromGroups(nil, KindEpisode), FromPath("/tv/Pilot.mkv")), KindEpisode)
	if title, kind, _, ok := Desired(got, false); !ok || kind != "series" || title != "Pilot" {
		t.Fatalf("no tags: %q %s ok=%v", title, kind, ok)
	}
}

func TestSeasonExtraUsesFileName(t *testing.T) {
	p := filepath.Join("Doctor Who 2005", "Season 09", "Featurettes", "Clara's Journey!.mkv")
	if title, kind, _, ok := Desired(FromPath(p), false); !ok || kind != "series" || title != "Clara's Journey!" {
		t.Fatalf("got %q %s ok=%v", title, kind, ok)
	}
	// No episode number, so the series form cannot be made.
	if _, _, reason, ok := Desired(FromPath(p), true); ok || reason != "series season or episode is missing" {
		t.Fatalf("series: reason %q ok=%v", reason, ok)
	}
}

func TestMovieFromPathIgnoresSeries(t *testing.T) {
	p := "/movies/Season 1/Movie 2x01.mkv"
	if f := FromPath(p); !f.SeriesHint {
		t.Fatalf("FromPath: %+v", f)
	}
	if f := MovieFromPath(p); f.SeriesHint || f.MovieTitle != "Movie 2x01" {
		t.Fatalf("MovieFromPath: %+v", f)
	}
}

func TestKindOf(t *testing.T) {
	for v, want := range map[string]Kind{"Movie": KindMovie, " movie ": KindMovie, "TV Show": KindEpisode, "tv show": KindEpisode, "Documentary": KindAuto, "": KindAuto} {
		if got := KindOf(v); got != want {
			t.Errorf("KindOf(%q) = %d, want %d", v, got, want)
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
