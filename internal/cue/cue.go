// Package cue parses CUE sheets, from .cue text files or embedded in FLAC.
package cue

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/afrunt/digi2tape/internal/i18n"
	"github.com/mewkiz/flac"
	"github.com/mewkiz/flac/meta"
	"golang.org/x/text/encoding/charmap"
)

// AudioExts are the audio extensions tried when a FILE entry is not found.
var AudioExts = []string{".flac", ".wav", ".mp3", ".ogg"}

// Track is one track of a sheet.
type Track struct {
	Number    int
	Title     string
	Performer string
	// File is the audio file as written in the sheet, or the resolved
	// absolute path after Resolve.
	File      string
	Available bool
	startCD   int64 // INDEX 01 in CD frames (1/75 s); -1 when startSmp is set
	startSmp  int64
}

// StartFrame returns the track start in source frames for the given rate.
func (t Track) StartFrame(rate int) int64 {
	if t.startCD < 0 {
		return t.startSmp
	}
	sec, ff := t.startCD/75, t.startCD%75
	return sec*int64(rate) + ff*int64(rate)/75
}

// Sheet is a parsed CUE sheet.
type Sheet struct {
	Title     string
	Performer string
	Tracks    []Track
}

// Decode returns cue text as UTF-8: valid UTF-8 (without a BOM) is kept,
// anything else is read as Windows-1251.
func Decode(b []byte) string {
	b = bytes.TrimPrefix(b, []byte("\xEF\xBB\xBF"))
	if utf8.Valid(b) {
		return string(b)
	}
	s, err := charmap.Windows1251.NewDecoder().Bytes(b)
	if err != nil {
		return string(b)
	}
	return string(s)
}

// fields splits a cue line into tokens, honouring double quotes.
func fields(line string) []string {
	var out []string
	for {
		line = strings.TrimLeft(line, " \t")
		if line == "" {
			return out
		}
		if line[0] == '"' {
			end := strings.IndexByte(line[1:], '"')
			if end < 0 {
				return append(out, line[1:])
			}
			out = append(out, line[1:1+end])
			line = line[2+end:]
			continue
		}
		end := strings.IndexAny(line, " \t")
		if end < 0 {
			return append(out, line)
		}
		out = append(out, line[:end])
		line = line[end:]
	}
}

func parseTime(s string, lineNo int) (int64, error) {
	p := strings.Split(s, ":")
	if len(p) != 3 {
		return 0, i18n.New("cue.badTime", s, lineNo)
	}
	var v [3]int64
	for i, x := range p {
		n, err := strconv.ParseInt(x, 10, 64)
		if err != nil || n < 0 {
			return 0, i18n.New("cue.badTime", s, lineNo)
		}
		v[i] = n
	}
	if v[1] > 59 || v[2] > 74 {
		return 0, i18n.New("cue.badTime", s, lineNo)
	}
	return (v[0]*60+v[1])*75 + v[2], nil
}

// Parse reads cue text (any supported encoding). FILE names are left as
// written; call Resolve to locate them.
func Parse(data []byte) (*Sheet, error) {
	text := Decode(data)
	sh := &Sheet{}
	file := ""
	cur := -1
	for i, raw := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		lineNo := i + 1
		f := fields(strings.TrimRight(raw, "\r"))
		if len(f) == 0 {
			continue
		}
		val := ""
		if len(f) > 1 {
			val = f[1]
		}
		switch strings.ToUpper(f[0]) {
		case "FILE":
			if len(f) >= 3 {
				file = strings.Join(f[1:len(f)-1], " ")
			} else {
				file = val
			}
			cur = -1
		case "TRACK":
			if file == "" {
				return nil, i18n.New("cue.trackBeforeFile", lineNo)
			}
			n, _ := strconv.Atoi(val)
			sh.Tracks = append(sh.Tracks, Track{Number: n, File: file, startCD: -2})
			cur = len(sh.Tracks) - 1
		case "TITLE":
			if cur >= 0 {
				sh.Tracks[cur].Title = val
			} else {
				sh.Title = val
			}
		case "PERFORMER":
			if cur >= 0 {
				sh.Tracks[cur].Performer = val
			} else {
				sh.Performer = val
			}
		case "INDEX":
			if cur < 0 || len(f) < 3 {
				continue
			}
			if n, _ := strconv.Atoi(f[1]); n == 1 {
				t, err := parseTime(f[2], lineNo)
				if err != nil {
					return nil, err
				}
				sh.Tracks[cur].startCD = t
			}
		}
	}
	if len(sh.Tracks) == 0 {
		return nil, i18n.New("cue.noTracks")
	}
	for i, t := range sh.Tracks {
		if t.startCD == -2 {
			return nil, i18n.New("cue.noIndex", t.Number)
		}
		if t.Performer == "" {
			sh.Tracks[i].Performer = sh.Performer
		}
		if i > 0 && sh.Tracks[i-1].File == t.File && t.startCD <= sh.Tracks[i-1].startCD {
			return nil, i18n.New("cue.order", t.Number)
		}
	}
	return sh, nil
}

// Resolve turns FILE names into absolute paths relative to dir and marks
// tracks whose file cannot be found as unavailable. A missing name is also
// tried with each supported audio extension.
func (s *Sheet) Resolve(dir string) {
	cache := map[string]string{}
	for i := range s.Tracks {
		name := s.Tracks[i].File
		path, ok := cache[name]
		if !ok {
			path = locate(dir, name)
			cache[name] = path
		}
		s.Tracks[i].Available = path != ""
		if path != "" {
			s.Tracks[i].File = path
		} else {
			s.Tracks[i].File = join(dir, name)
		}
	}
}

func join(dir, name string) string {
	return filepath.Join(dir, filepath.FromSlash(strings.ReplaceAll(name, `\`, "/")))
}

func locate(dir, name string) string {
	p := join(dir, name)
	if isFile(p) {
		return p
	}
	base := strings.TrimSuffix(p, filepath.Ext(p))
	for _, ext := range AudioExts {
		for _, e := range []string{ext, strings.ToUpper(ext)} {
			if isFile(base + e) {
				return base + e
			}
		}
	}
	return ""
}

func isFile(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// Load reads and resolves a .cue file.
func Load(path string) (*Sheet, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	sh, err := Parse(b)
	if err != nil {
		return nil, err
	}
	sh.Resolve(filepath.Dir(path))
	return sh, nil
}

// Embedded returns the cue sheet stored inside a FLAC file, from a CUESHEET
// Vorbis comment (preferred, it has titles) or the CUESHEET metadata block.
// It returns nil when the file has none. Every track refers to path.
func Embedded(path string) (*Sheet, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	s, err := flac.Parse(f)
	if err != nil {
		return nil, err
	}
	var block *meta.CueSheet
	for _, b := range s.Blocks {
		switch body := b.Body.(type) {
		case *meta.VorbisComment:
			for _, tag := range body.Tags {
				if strings.EqualFold(tag[0], "CUESHEET") && strings.TrimSpace(tag[1]) != "" {
					sh, err := Parse([]byte(tag[1]))
					if err != nil {
						return nil, err
					}
					for i := range sh.Tracks {
						sh.Tracks[i].File, sh.Tracks[i].Available = path, true
					}
					return sh, nil
				}
			}
		case *meta.CueSheet:
			block = body
		}
	}
	if block == nil {
		return nil, nil
	}
	sh := &Sheet{}
	for _, t := range block.Tracks {
		if len(t.Indicies) == 0 || !t.IsAudio { // lead-out or data track
			continue
		}
		start := t.Offset
		for _, idx := range t.Indicies {
			if idx.Num == 1 {
				start += idx.Offset
			}
		}
		sh.Tracks = append(sh.Tracks, Track{Number: int(t.Num), File: path, Available: true, startCD: -1, startSmp: int64(start)})
	}
	if len(sh.Tracks) == 0 {
		return nil, nil
	}
	return sh, nil
}
