// Package batch sets the Matroska segment title on MKV files.
package batch

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"

	"github.com/gravity-zero/mkvgo/matroska"

	"syncmkv/internal/name"
)

const (
	ActChange = "change"
	ActSame   = "same"
	ActSkip   = "skip"
	ActError  = "error"
)

// Result is one file.
type Result struct {
	Path   string
	Old    string
	New    string
	Kind   string
	Action string
	Reason string
	Notes  []string
	Mark   string
}

// fileOpts controls a write. Rewrite allows a full file copy when the new
// title does not fit in the header. It is off unless the user passes -rewrite.
// series selects "Series - S01E01 - Title". It is off unless the user passes -series.
type fileOpts struct {
	apply   bool
	rewrite bool
	series  bool
	kind    name.Kind
	mark    bool
}

const (
	optMovie   = "-m (-show-title-is-movie)"
	optEpisode = "-e (-show-title-is-episode)"

	noteShowIsTitle = "SHOW is the same as TITLE, so this could be a movie or an episode. Pass " + optMovie + " if all files are movies, or " + optEpisode + " if all files are episodes."
	noteTitleIsShow = "The episode title is the same as the show name, so it is left out. Pass " + optEpisode + " to keep it."
	noteMadeMovie   = "%s makes this file a movie. Without it, the file is an episode. Make sure that it is a movie."
	noteMadeEpisode = "%s makes this file an episode. Without it, the file is a movie. Make sure that it is an episode."
	noteTitleKept   = "The episode title is the same as the show name. %s keeps it."
	noteOverride    = "CONTENT_TYPE is %q. %s overrides it."
	noteMarkKept    = "CONTENT_TYPE is %q, so -mark does not change it."
)

func contentFor(kind name.Kind) (value, targetType string) {
	if kind == name.KindMovie {
		return name.ContentMovie, "MOVIE"
	}
	return name.ContentEpisode, "EPISODE"
}

// File reads one MKV file and sets the segment title when apply is true.
func File(ctx context.Context, path string, opt fileOpts) (Result, error) {
	c, err := matroska.OpenMeta(ctx, path, matroska.WithTags(), matroska.WithChapters(), matroska.WithoutAttachmentData())
	if err != nil {
		return Result{Path: path, Action: ActError}, err
	}
	groups := groupsOf(c.Tags)
	auto := name.FromGroups(groups, name.KindAuto)
	tagKind := name.KindOf(auto.ContentType)
	kind, source := opt.kind, optMovie
	if kind == name.KindEpisode {
		source = optEpisode
	}
	fromTag := kind == name.KindAuto && tagKind != name.KindAuto
	if fromTag {
		kind, source = tagKind, fmt.Sprintf("CONTENT_TYPE %q", auto.ContentType)
	}
	tags := name.FromGroups(groups, kind)
	fields := func(p string) name.Fields {
		pf := name.FromPath(p)
		if kind == name.KindMovie {
			pf = name.MovieFromPath(p)
		}
		return name.Assume(name.Merge(tags, pf), kind)
	}

	title, k, reason, ok := name.Desired(fields(path), opt.series)
	res := Result{Path: path, Old: c.Info.Title, New: title, Kind: k}
	_, autoKind, _, _ := name.Desired(name.Merge(auto, name.FromPath(path)), opt.series)
	switch kind {
	case name.KindAuto:
		if tags.ShowIsTitle {
			res.Notes = append(res.Notes, noteShowIsTitle)
		} else if tags.TitleIsShow {
			res.Notes = append(res.Notes, noteTitleIsShow)
		}
	case name.KindMovie:
		if autoKind == "series" {
			res.Notes = append(res.Notes, fmt.Sprintf(noteMadeMovie, source))
		}
	case name.KindEpisode:
		if autoKind == "movie" {
			res.Notes = append(res.Notes, fmt.Sprintf(noteMadeEpisode, source))
		}
		if tags.TitleIsShow {
			res.Notes = append(res.Notes, fmt.Sprintf(noteTitleKept, source))
		}
	}
	if opt.kind != name.KindAuto && tagKind != name.KindAuto && tagKind != opt.kind {
		res.Notes = append(res.Notes, fmt.Sprintf(noteOverride, auto.ContentType, source))
	}
	if !ok {
		res.Action = ActSkip
		res.Reason = reason
		return res, nil
	}
	if opt.mark {
		value, _ := contentFor(opt.kind)
		switch {
		case auto.ContentType == "":
			res.Mark = value
		case !strings.EqualFold(auto.ContentType, value):
			res.Notes = append(res.Notes, fmt.Sprintf(noteMarkKept, auto.ContentType))
		}
	}
	// A "_" in the path can stand for a character that a file name cannot hold.
	wild, _, _, wildOK := name.Desired(fields(name.WildPath(path)), opt.series)
	if res.Mark == "" && (c.Info.Title == title || (wildOK && name.Same(c.Info.Title, wild))) {
		res.Action = ActSame
		if fromTag {
			// A kind that CONTENT_TYPE gives was trusted when the tag was written.
			res.Notes = nil
		}
		return res, nil
	}
	res.Action = ActChange
	if !opt.apply {
		return res, nil
	}
	e := edit{title: title, mark: res.Mark}
	_, e.targetType = contentFor(opt.kind)
	err = matroska.EditInPlace(ctx, path, editor(c, e))
	if needsFullRewrite(err) {
		if !opt.rewrite {
			res.Action = ActSkip
			res.Reason = "needs a full rewrite; pass -rewrite"
			return res, nil
		}
		err = rewrite(ctx, path, c, e)
		res.Reason = "full rewrite"
	}
	if err != nil {
		res.Action = ActError
		return res, err
	}
	return res, nil
}

func groupsOf(tags []matroska.Tag) []name.Group {
	out := make([]name.Group, 0, len(tags))
	for _, t := range tags {
		out = append(out, name.Group{Level: t.TargetTypeValue, Items: itemsOf(t.SimpleTags)})
	}
	return out
}

// withContentType adds CONTENT_TYPE to a copy of tags, at the movie or episode level.
func withContentType(tags []matroska.Tag, value, targetType string) []matroska.Tag {
	add := matroska.SimpleTag{Name: "CONTENT_TYPE", Value: value}
	out := slices.Clone(tags)
	for i := range out {
		t := &out[i]
		if t.FileLevel() && (t.TargetTypeValue == 0 || t.TargetTypeValue == 50) {
			t.SimpleTags = append(slices.Clone(t.SimpleTags), add)
			return out
		}
	}
	return append(out, matroska.Tag{TargetTypeValue: 50, TargetType: targetType, SimpleTags: []matroska.SimpleTag{add}})
}

func itemsOf(tags []matroska.SimpleTag) []name.Item {
	var out []name.Item
	for _, t := range tags {
		if t.Name != "" && t.Value != "" {
			out = append(out, name.Item{Name: t.Name, Value: t.Value})
		}
		out = append(out, itemsOf(t.SubTags)...)
	}
	return out
}

func needsFullRewrite(err error) bool {
	return err != nil && errors.Is(err, matroska.ErrNoRoomInPlace)
}

type edit struct {
	title, mark, targetType string
}

// editor sets the title and re-applies tags and chapters. The edit calls
// do not read tags, so without this they are dropped on write.
func editor(src *matroska.Container, e edit) func(*matroska.Container) {
	return func(c *matroska.Container) {
		c.Info.Title = e.title
		if len(c.Tags) == 0 {
			c.Tags = src.Tags
		}
		if e.mark != "" {
			c.Tags = withContentType(c.Tags, e.mark, e.targetType)
		}
		if len(c.Chapters) == 0 {
			c.Chapters = src.Chapters
		}
	}
}

func rewrite(ctx context.Context, path string, src *matroska.Container, e edit) error {
	tmp := path + ".syncmkv.tmp"
	err := matroska.EditMetadata(ctx, path, tmp, editor(src, e))
	if err != nil {
		os.Remove(tmp)
		return err
	}
	if st, err := os.Stat(path); err == nil {
		_ = os.Chmod(tmp, st.Mode().Perm())
	}
	if err := replaceFile(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

func replaceFile(tmp, dst string) error {
	if runtime.GOOS == "windows" {
		bak := dst + ".syncmkv.bak"
		_ = os.Remove(bak)
		if err := os.Rename(dst, bak); err != nil {
			return err
		}
		if err := os.Rename(tmp, dst); err != nil {
			_ = os.Rename(bak, dst)
			return err
		}
		return os.Remove(bak)
	}
	return os.Rename(tmp, dst)
}

// Version is set at build time with -ldflags "-X syncmkv/internal/batch.Version=...".
var Version = "dev"

// Run is the command entry point.
func Run(args []string, stdout, stderr io.Writer) int {
	apply := false
	rewrite := false
	series := false
	showIsMovie := false
	showIsEpisode := false
	mark := false
	recurse := true
	verbose := false
	var paths []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "-") {
			paths = append(paths, a)
			continue
		}
		// A long option can start with one or two dashes.
		switch strings.TrimPrefix(a[1:], "-") {
		case "a", "apply":
			apply = true
		case "r", "rewrite":
			rewrite = true
		case "s", "series":
			series = true
		case "m", "show-title-is-movie":
			showIsMovie = true
		case "e", "show-title-is-episode":
			showIsEpisode = true
		case "t", "mark":
			mark = true
		case "recurse", "recurse=true":
			recurse = true
		case "n", "recurse=false":
			recurse = false
		case "v", "verbose":
			verbose = true
		case "V", "version":
			fmt.Fprintf(stdout, "syncmkv %s\n", Version)
			return 0
		case "h", "help":
			fmt.Fprint(stderr, usage)
			return 0
		default:
			fmt.Fprintf(stderr, "unknown option %s\n%s", a, usage)
			return 2
		}
	}
	kind := name.KindAuto
	switch {
	case showIsMovie && showIsEpisode:
		fmt.Fprintf(stderr, "pass -show-title-is-movie or -show-title-is-episode, not both\n")
		return 2
	case showIsMovie:
		kind = name.KindMovie
	case showIsEpisode:
		kind = name.KindEpisode
	}
	if mark && kind == name.KindAuto {
		fmt.Fprintf(stderr, "-mark needs -show-title-is-movie or -show-title-is-episode\n")
		return 2
	}
	if len(paths) == 0 {
		paths = []string{"."}
	}
	files, errs := collect(paths, recurse)
	code := 0
	for _, err := range errs {
		fmt.Fprintf(stderr, "ERROR %v\n", err)
		code = 1
	}
	ctx := context.Background()
	var change, same, skip, failed int
	for _, path := range files {
		res, err := File(ctx, path, fileOpts{apply: apply, rewrite: rewrite, series: series, kind: kind, mark: mark})
		switch res.Action {
		case ActChange:
			change++
			word := "WOULD"
			if apply {
				word = "OK"
			}
			fmt.Fprintf(stdout, "%s %s\n  old: %q\n  new: %q\n", word, res.Path, res.Old, res.New)
			if res.Mark != "" {
				fmt.Fprintf(stdout, "  add tag: CONTENT_TYPE = %q\n", res.Mark)
			}
			if res.Reason != "" {
				fmt.Fprintf(stdout, "  %s\n", res.Reason)
			}
			printNote(stdout, res)
		case ActSame:
			same++
			if verbose || len(res.Notes) > 0 {
				fmt.Fprintf(stdout, "SAME %s\n  %q\n", res.Path, res.Old)
				printNote(stdout, res)
			}
		case ActSkip:
			skip++
			fmt.Fprintf(stdout, "SKIP %s\n  %s\n", res.Path, res.Reason)
			printNote(stdout, res)
		default:
			failed++
			code = 1
			fmt.Fprintf(stderr, "ERROR %s\n  %v\n", path, err)
		}
	}
	if !apply {
		fmt.Fprintf(stdout, "dry run, no file was written\n")
	}
	fmt.Fprintf(stdout, "change %d, same %d, skip %d, error %d\n", change, same, skip, failed)
	return code
}

func printNote(w io.Writer, res Result) {
	for _, n := range res.Notes {
		fmt.Fprintf(w, "  note: %s\n", n)
	}
}

func collect(paths []string, recurse bool) ([]string, []error) {
	var files []string
	var errs []error
	for _, p := range paths {
		if isPattern(p) {
			if err := collectPattern(p, recurse, &files); err != nil {
				errs = append(errs, err)
			}
			continue
		}
		info, err := os.Stat(p)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if !info.IsDir() {
			if !isMKV(p) {
				errs = append(errs, fmt.Errorf("%s: not an MKV file", p))
				continue
			}
			files = append(files, p)
			continue
		}
		if !recurse {
			ents, err := os.ReadDir(p)
			if err != nil {
				errs = append(errs, err)
				continue
			}
			for _, ent := range ents {
				if ent.IsDir() || !isMKV(ent.Name()) {
					continue
				}
				files = append(files, filepath.Join(p, ent.Name()))
			}
			continue
		}
		// The start directory often holds only genre folders. Walk those folders.
		err = filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				errs = append(errs, err)
				return nil
			}
			if isDirectory(d) || !isMKV(path) {
				return nil
			}
			files = append(files, path)
			return nil
		})
		if err != nil {
			errs = append(errs, err)
		}
	}
	sort.Strings(files)
	return files, errs
}

func isPattern(p string) bool {
	return strings.ContainsAny(p, "*?[")
}

// collectPattern finds MKV files for a pattern such as *.mkv.
// zsh expands an unquoted pattern before this program starts.
func collectPattern(p string, recurse bool, files *[]string) error {
	dir, pat := filepath.Split(p)
	if dir == "" {
		dir = "."
	}
	if _, err := filepath.Match(pat, ""); err != nil {
		return fmt.Errorf("%s: %w", p, err)
	}
	add := func(path, name string) {
		if isMKV(name) && matchName(pat, name) {
			*files = append(*files, path)
		}
	}
	if !recurse {
		ents, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		for _, ent := range ents {
			if ent.IsDir() {
				continue
			}
			add(filepath.Join(dir, ent.Name()), ent.Name())
		}
		return nil
	}
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || isDirectory(d) {
			return nil
		}
		add(path, d.Name())
		return nil
	})
}

func matchName(pattern, name string) bool {
	ok, err := filepath.Match(pattern, name)
	if err == nil && ok {
		return true
	}
	ok, err = filepath.Match(strings.ToLower(pattern), strings.ToLower(name))
	return err == nil && ok
}

func isMKV(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".mkv")
}

// isDirectory reports a directory. Some mounts omit the type in the directory
// listing. Stat the entry when the type is unknown.
func isDirectory(d fs.DirEntry) bool {
	if d.Type() != ^fs.FileMode(0) {
		return d.IsDir()
	}
	info, err := d.Info()
	return err == nil && info.IsDir()
}

const usage = `syncmkv sets the segment title of MKV files.

A movie uses the movie title tag.
A series uses the series name, the season number, and the episode number.
The episode name is added when the tags contain it.
A missing tag is read from the folder name and the file name.

The program does not write a file until you pass -apply.

Usage:
  syncmkv [options] [path...]

A directory includes MKV files in its subdirectories.
The top directory does not need to contain an MKV file.
No path means the current directory.
In zsh, quote a file pattern. An unquoted *.mkv stops in zsh when this directory has no MKV file.
  syncmkv -recurse '*.mkv'
  syncmkv .

Options:
  -a, -apply                  write the new title
  -s, -series                 set a TV title to "Series - S01E01 - Title"
  -r, -rewrite                allow a full file copy when the title does not fit in the header
  -m, -show-title-is-movie    interpret every file as a movie
  -e, -show-title-is-episode  interpret every file as an episode
  -t, -mark                   add CONTENT_TYPE "Movie" (-m) or "TV Show" (-e) to a file that has none
  -n, -recurse=false          do not process subdirectories
  -v, -verbose                show files that already have the correct title
  -V, -version                show the program version
  -h, -help                   show this help

A long option can also start with two dashes, such as --apply.
Give each short option separately: -a -s, not -as.
Give -m or -e, not both. -mark needs one of them.

-m ignores the show, season and episode tags, and reads the path as a movie.
-e lets the path give the season and episode numbers, and keeps an episode
title that is the same as the show name.
Without -m or -e, CONTENT_TYPE "Movie" or "TV Show" in the file does the same.
-mark never changes or removes a tag.

A note shows on each file where SHOW is the same as TITLE and a season or
episode number is set. Such a file can be a movie or an episode.
A note shows on each episode whose title is the same as the show name.
Without -e, that episode title is left out.
A note shows on each file that -m or -e makes a different kind.
`
