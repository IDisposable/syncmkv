package name

import (
	"path/filepath"
	"strings"
	"testing"
)

var pathSeeds = []string{
	filepath.Join("Doctor Who 2005", "Season 09", "Featurettes", "Clara's Journey!.mkv"),
	filepath.Join("TV", "Marvel_s Agents", "Season 1", "S01E02 - Who_s There_.mkv"),
	filepath.Join("Movies", "What Time_ (2001).mkv"),
	filepath.Join("tv", "The Show", "Season 01", "S01E01.mkv"),
	filepath.Join("tv", "Show", "Specials", "05 - Pilot.mkv"),
	"Show.Name.S01E02E03.1080p.WEB-DL.x264-GRP.mkv",
	"Show - 1x05 - Title.mkv",
	"A View to a Kill (1985) [1080p] {imdb-tt0090264}.mkv",
	"1917.mkv",
	"",
}

// A title from a path is not empty and has no space at either end.
func FuzzFromPath(f *testing.F) {
	for _, s := range pathSeeds {
		f.Add(s, false)
		f.Add(s, true)
	}
	f.Fuzz(func(t *testing.T, path string, series bool) {
		for _, fields := range []Fields{FromPath(path), MovieFromPath(path), FromPath(WildPath(path))} {
			title, _, _, ok := Desired(fields, series)
			if ok && (title == "" || title != strings.TrimSpace(title)) {
				t.Fatalf("path %q: title %q", path, title)
			}
		}
	})
}

// WildPath changes only "_", so each wildcard matches the "_" it replaced.
func FuzzWildPath(f *testing.F) {
	for _, s := range pathSeeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, path string) {
		if !Same(path, WildPath(path)) {
			t.Fatalf("path %q does not match %q", path, WildPath(path))
		}
	})
}

func FuzzSame(f *testing.F) {
	f.Add("What Time?", "What Time_")
	f.Add("", "x")
	f.Fuzz(func(t *testing.T, a, b string) {
		if !Same(a, a) {
			t.Fatalf("%q does not match itself", a)
		}
		if Same(a, a+"x") {
			t.Fatalf("%q matches a longer text", a)
		}
		if r := []rune(a); len(r) > 0 {
			r[0] = wild
			if !Same(a, string(r)) {
				t.Fatalf("%q does not match %q", a, string(r))
			}
		}
		if Same(a, b) != Same(b, a) && !strings.ContainsRune(a+b, wild) {
			t.Fatalf("Same is not symmetric for %q and %q", a, b)
		}
	})
}
