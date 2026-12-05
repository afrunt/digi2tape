// Package tracklist renders the cassettes of a project as a plain-text track
// list in the layout of the mixtape.txt report from afrunt/mixtape.
package tracklist

import (
	"fmt"
	"strconv"
	"strings"
)

// Numbering modes.
const (
	NumberContinuous = "continuous"
	NumberPerSide    = "perSide"
)

// Options select what the text contains.
type Options struct {
	// IncludeArtist prints "Artist - Title" (the title alone when the
	// artist is empty).
	IncludeArtist bool `json:"includeArtist"`
	// Numbering is NumberContinuous (across all cassettes) or NumberPerSide.
	Numbering string `json:"numbering"`
	// Header prints the Length, Duration and Sides lines of each cassette.
	Header bool `json:"header"`
	// Labels appends the cassette label to its "Tape N" heading.
	Labels bool `json:"labels"`
	// TrackDurations prints the m:ss duration on each track line.
	TrackDurations bool `json:"trackDurations"`
	// TrackNumbers prints the NN. number on each track line.
	TrackNumbers bool `json:"trackNumbers"`
}

// Defaults reproduce the mixtape.txt layout.
func Defaults() Options {
	return Options{Numbering: NumberContinuous, Header: true, Labels: true, TrackDurations: true, TrackNumbers: true}
}

// Normalize replaces unsupported values with defaults.
func (o Options) Normalize() Options {
	if o.Numbering != NumberContinuous && o.Numbering != NumberPerSide {
		o.Numbering = NumberContinuous
	}
	return o
}

// Track is one line of a side.
type Track struct {
	Title      string
	Artist     string
	DurationMs int64
}

// Cassette is one tape with both sides in play order.
type Cassette struct {
	Label   string
	Minutes int
	A, B    []Track
}

// Render returns the text without a trailing newline. Cassettes without
// tracks are left out but keep their board number; "" when there are none.
func Render(cassettes []Cassette, o Options) string {
	o = o.Normalize()
	entries := Entries(cassettes, o)
	var b strings.Builder
	for i, c := range cassettes {
		if len(c.A) == 0 && len(c.B) == 0 {
			continue
		}
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "Tape %d", i+1)
		if label := strings.TrimSpace(c.Label); o.Labels && label != "" {
			b.WriteString(" — " + label)
		}
		b.WriteString("\n")
		if o.Header {
			a, bs := seconds(c.A), seconds(c.B)
			fmt.Fprintf(&b, "Length: %d\nDuration: %s\nSides: %s/%s\n\n", c.Minutes, hhmmss(a+bs), hhmmss(a), hhmmss(bs))
		}
		for si := range 2 {
			if si == 1 {
				b.WriteString("\n")
			}
			b.WriteString([]string{"Side A\n", "Side B\n"}[si])
			for _, e := range entries[i][si] {
				if e.Number != "" {
					b.WriteString(e.Number + ". ")
				}
				if e.Duration != "" {
					b.WriteString(e.Duration + ". ")
				}
				b.WriteString(e.Text + "\n")
			}
		}
	}
	return strings.TrimSuffix(b.String(), "\n")
}

// Entry is one formatted track line. Number and Duration are "" when the
// options leave them out.
type Entry struct {
	Number   string
	Duration string
	Text     string
}

// Entries formats every track by the options, per cassette and side (A, B),
// numbered as Render numbers them.
func Entries(cassettes []Cassette, o Options) [][2][]Entry {
	o = o.Normalize()
	width := padWidth(cassettes, o.Numbering)
	out := make([][2][]Entry, len(cassettes))
	n := 0
	for i, c := range cassettes {
		for si, side := range [][]Track{c.A, c.B} {
			if o.Numbering == NumberPerSide {
				n = 0
			}
			es := make([]Entry, 0, len(side))
			for _, t := range side {
				n++
				e := Entry{Text: label(t, o.IncludeArtist)}
				if o.TrackNumbers {
					e.Number = fmt.Sprintf("%0*d", width, n)
				}
				if o.TrackDurations {
					e.Duration = mss(t.DurationMs / 1000)
				}
				es = append(es, e)
			}
			out[i][si] = es
		}
	}
	return out
}

// SideSeconds sums whole seconds per track, matching the track lines.
func SideSeconds(side []Track) int64 { return seconds(side) }

// MSS formats seconds as m:ss.
func MSS(sec int64) string { return mss(sec) }

// padWidth is the number width: at least 2 digits, wide enough for the
// largest number printed.
func padWidth(cassettes []Cassette, numbering string) int {
	top := 0
	for _, c := range cassettes {
		if numbering == NumberPerSide {
			top = max(top, len(c.A), len(c.B))
		} else {
			top += len(c.A) + len(c.B)
		}
	}
	return max(2, len(strconv.Itoa(top)))
}

func label(t Track, withArtist bool) string {
	if a := strings.TrimSpace(t.Artist); withArtist && a != "" {
		return a + " - " + t.Title
	}
	return t.Title
}

// seconds sums whole seconds per track, so totals match the track lines.
func seconds(side []Track) int64 {
	var s int64
	for _, t := range side {
		s += t.DurationMs / 1000
	}
	return s
}

func hhmmss(sec int64) string {
	return fmt.Sprintf("%02d:%02d:%02d", sec/3600, sec%3600/60, sec%60)
}

func mss(sec int64) string { return fmt.Sprintf("%d:%02d", sec/60, sec%60) }
