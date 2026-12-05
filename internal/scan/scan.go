// Package scan turns files and folders into import candidates: one per plain
// audio file and one per cue track.
package scan

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/afrunt/digi2tape/internal/convert"
	"github.com/afrunt/digi2tape/internal/cue"
	"github.com/afrunt/digi2tape/internal/i18n"
	"github.com/afrunt/digi2tape/internal/playlist"
)

// Exts are the recognised file extensions.
var Exts = []string{".mp3", ".wav", ".flac", ".ogg", ".cue"}

// Candidate is one importable track.
type Candidate struct {
	// Key identifies the candidate within one scan.
	Key        string        `json:"key"`
	Path       string        `json:"path"`
	CuePath    string        `json:"cuePath"`
	CueTrack   int           `json:"cueTrack"`
	Title      string        `json:"title"`
	Artist     string        `json:"artist"`
	Album      string        `json:"album"`
	TrackNo    int           `json:"trackNo"`
	DurationMs int64         `json:"durationMs"`
	Range      convert.Range `json:"range"`
	// Group is the folder the candidate was found in, for display.
	Group string `json:"group"`
	Error string `json:"error"`
	// Playlist is the playlist the candidate came from; Order keeps its
	// position there.
	Playlist string `json:"playlist"`
	Order    int    `json:"order"`
	// InProject marks a source that the open project already holds.
	InProject bool `json:"inProject"`
	// Folder marks a scan that included a folder, which always goes through
	// the import picker.
	Folder bool `json:"folder"`
}

func supported(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	for _, e := range Exts {
		if e == ext {
			return true
		}
	}
	return false
}

func hidden(name string) bool { return strings.HasPrefix(name, ".") }

// Collect expands paths (files or folders, recursively) into supported files,
// skipping hidden entries.
func Collect(ctx context.Context, paths []string) ([]string, error) {
	var out []string
	seen := map[string]bool{}
	add := func(p string) {
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	for _, root := range paths {
		st, err := os.Stat(root)
		if err != nil {
			return nil, err
		}
		if !st.IsDir() {
			if supported(root) {
				add(root)
			}
			continue
		}
		err = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if p != root && hidden(d.Name()) {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if !d.IsDir() && supported(d.Name()) {
				add(p)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Scan returns the candidates found in paths, ordered by folder, then tag
// track number, then natural file name. Audio files referenced by a cue
// sheet are listed only through the sheet.
//
// Playlists given directly in paths list their entries in playlist order;
// a folder walk never reads playlists.
func Scan(ctx context.Context, paths []string) ([]Candidate, error) {
	var lists, rest []string
	for _, p := range paths {
		if playlist.Is(p) {
			lists = append(lists, p)
		} else {
			rest = append(rest, p)
		}
	}
	files, err := Collect(ctx, rest)
	if err != nil {
		return nil, err
	}
	folder := false
	for _, p := range rest {
		if fi, err := os.Stat(p); err == nil && fi.IsDir() {
			folder = true
		}
	}
	var cues, audio []string
	for _, f := range files {
		if strings.EqualFold(filepath.Ext(f), ".cue") {
			cues = append(cues, f)
		} else {
			audio = append(audio, f)
		}
	}
	covered := map[string]bool{}
	var out []Candidate
	for _, c := range cues {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		sh, err := cue.Load(c)
		if err != nil {
			out = append(out, Candidate{Key: c, Path: c, CuePath: c, Title: base(c), Group: filepath.Dir(c), Error: err.Error()})
			continue
		}
		for _, t := range sh.Tracks {
			if t.Available {
				covered[t.File] = true
			}
		}
		out = append(out, fromSheet(sh, c)...)
	}
	for _, a := range audio {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if covered[a] {
			continue
		}
		if strings.EqualFold(filepath.Ext(a), ".flac") {
			if sh, err := cue.Embedded(a); err == nil && sh != nil {
				out = append(out, fromSheet(sh, a)...)
				continue
			}
		}
		out = append(out, plain(a))
	}
	for _, pl := range lists {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		out = append(out, fromPlaylist(pl)...)
	}
	for i := range out {
		out[i].Folder = folder
	}
	sortCandidates(out)
	return out, nil
}

// fromPlaylist lists the entries of a playlist in order.
func fromPlaylist(pl string) []Candidate {
	l, err := playlist.Load(pl)
	if err != nil {
		return []Candidate{{Key: pl, Path: pl, Title: base(pl), Group: pl, Playlist: pl, Error: err.Error()}}
	}
	var out []Candidate
	add := func(cs ...Candidate) {
		for _, c := range cs {
			c.Key = pl + "|" + strconv.Itoa(len(out)) + "|" + c.Key
			c.Group, c.Playlist, c.Order = pl, pl, len(out)
			out = append(out, c)
		}
	}
	for _, e := range l.Paths {
		if _, err := os.Stat(e); err != nil {
			add(Candidate{Key: e, Path: e, Title: base(e), Error: i18n.T("cue.fileMissing", e)})
			continue
		}
		switch ext := strings.ToLower(filepath.Ext(e)); {
		case ext == ".cue":
			sh, err := cue.Load(e)
			if err != nil {
				add(Candidate{Key: e, Path: e, CuePath: e, Title: base(e), Error: err.Error()})
				continue
			}
			add(fromSheet(sh, e)...)
		case ext == ".flac":
			if sh, err := cue.Embedded(e); err == nil && sh != nil {
				add(fromSheet(sh, e)...)
			} else {
				add(plain(e))
			}
		case supported(e):
			add(plain(e))
		default:
			add(Candidate{Key: e, Path: e, Title: base(e), Error: convert.ErrUnsupported.Error()})
		}
	}
	if l.Skipped > 0 {
		add(Candidate{Key: "skipped", Path: pl, Title: base(pl), Error: i18n.T("playlist.skipped", l.Skipped)})
	}
	if len(out) == 0 {
		add(Candidate{Key: pl, Path: pl, Title: base(pl), Error: i18n.T("playlist.empty")})
	}
	return out
}

func base(p string) string { return strings.TrimSuffix(filepath.Base(p), filepath.Ext(p)) }

func plain(path string) Candidate {
	c := Candidate{Key: path, Path: path, Group: filepath.Dir(path), Title: base(path)}
	info, err := convert.Probe(path)
	if err != nil {
		c.Error = err.Error()
		return c
	}
	if info.Tags.Title != "" {
		c.Title = info.Tags.Title
	}
	c.Artist, c.Album, c.TrackNo = info.Tags.Artist, info.Tags.Album, info.Tags.TrackNo
	c.DurationMs = info.DurationMs(info.Frames)
	return c
}

// fromSheet lists the tracks of a sheet; src is the .cue or the FLAC holding it.
func fromSheet(sh *cue.Sheet, src string) []Candidate {
	probes := map[string]convert.Info{}
	errs := map[string]error{}
	var out []Candidate
	for i, t := range sh.Tracks {
		c := Candidate{Key: src + "#" + strconv.Itoa(t.Number), Path: t.File, CuePath: src, CueTrack: t.Number,
			Title: t.Title, Artist: t.Performer, Album: sh.Title, TrackNo: t.Number, Group: filepath.Dir(src)}
		if c.Title == "" {
			c.Title = strings.TrimSpace(sh.Title + " " + strconv.Itoa(t.Number))
		}
		if !t.Available {
			c.Error = convert.ErrUnsupported.Error()
			if _, err := os.Stat(t.File); err != nil {
				c.Error = i18n.T("cue.fileMissing", t.File)
			}
			out = append(out, c)
			continue
		}
		info, ok := probes[t.File]
		if !ok && errs[t.File] == nil {
			var err error
			info, err = convert.Probe(t.File)
			if err != nil {
				errs[t.File] = err
			} else {
				probes[t.File] = info
				ok = true
			}
		}
		if !ok {
			c.Error = errs[t.File].Error()
			out = append(out, c)
			continue
		}
		start := t.StartFrame(info.Rate)
		var end int64
		if i+1 < len(sh.Tracks) && sh.Tracks[i+1].File == t.File {
			end = sh.Tracks[i+1].StartFrame(info.Rate)
		}
		c.Range = convert.Range{StartFrame: start, EndFrame: end}
		stop := end
		if stop <= 0 {
			stop = info.Frames
		}
		if stop > start {
			c.DurationMs = info.DurationMs(stop - start)
		}
		if c.Album == "" {
			c.Album = info.Tags.Album
		}
		out = append(out, c)
	}
	return out
}

func sortCandidates(cs []Candidate) {
	sort.SliceStable(cs, func(i, j int) bool {
		a, b := cs[i], cs[j]
		if a.Playlist != "" && a.Playlist == b.Playlist {
			return a.Order < b.Order
		}
		if a.Group != b.Group {
			return Natural(a.Group, b.Group)
		}
		if a.CuePath != "" && a.CuePath == b.CuePath {
			return a.CueTrack < b.CueTrack
		}
		if a.TrackNo > 0 && b.TrackNo > 0 && a.TrackNo != b.TrackNo && a.CuePath == "" && b.CuePath == "" {
			return a.TrackNo < b.TrackNo
		}
		an, bn := a.Path, b.Path
		if a.CuePath != "" {
			an = a.CuePath
		}
		if b.CuePath != "" {
			bn = b.CuePath
		}
		return Natural(filepath.Base(an), filepath.Base(bn))
	})
}

// Natural reports whether a sorts before b, comparing digit runs by value
// and letters case-insensitively.
func Natural(a, b string) bool {
	a, b = strings.ToLower(a), strings.ToLower(b)
	for a != "" && b != "" {
		da, db := digits(a), digits(b)
		if da > 0 && db > 0 {
			na, nb := strings.TrimLeft(a[:da], "0"), strings.TrimLeft(b[:db], "0")
			if len(na) != len(nb) {
				return len(na) < len(nb)
			}
			if na != nb {
				return na < nb
			}
			a, b = a[da:], b[db:]
			continue
		}
		if a[0] != b[0] {
			return a[0] < b[0]
		}
		a, b = a[1:], b[1:]
	}
	return len(a) < len(b)
}

func digits(s string) int {
	n := 0
	for n < len(s) && s[n] >= '0' && s[n] <= '9' {
		n++
	}
	return n
}
