package layout

import (
	"cmp"
	"slices"
	"strings"

	"github.com/afrunt/digi2tape/internal/i18n"
	"github.com/afrunt/digi2tape/internal/project"
	"github.com/afrunt/digi2tape/internal/scan"
	"github.com/afrunt/digi2tape/internal/tape"
)

// SortKeys are the keys SortList accepts.
var SortKeys = []string{"title", "artist", "album", "duration", "source"}

// SortList stably sorts one track list (cassetteID "" is Unassigned) by key.
// A locked side refuses.
func SortList(l *project.Layout, cassetteID, side, key string, desc bool) error {
	list, s, err := l.List(cassetteID, side)
	if err != nil {
		return err
	}
	if s != nil && s.Locked {
		return i18n.New("project.sideLocked", side)
	}
	if !slices.Contains(SortKeys, key) {
		return i18n.New("layout.badSortKey", key)
	}
	dur := durations(l)
	track := func(id string) project.Track {
		if t := l.Track(id); t != nil {
			return *t
		}
		return project.Track{}
	}
	text := func(a, b string) int { return cmp.Compare(strings.ToLower(a), strings.ToLower(b)) }
	compare := func(x, y string) int {
		a, b := track(x), track(y)
		switch key {
		case "title":
			return text(a.Title, b.Title)
		case "artist":
			return text(a.Artist, b.Artist)
		case "album":
			return text(a.Album, b.Album)
		case "duration":
			return cmp.Compare(dur[x], dur[y])
		default:
			switch {
			case a.Source.Path != b.Source.Path && scan.Natural(a.Source.Path, b.Source.Path):
				return -1
			case a.Source.Path != b.Source.Path && scan.Natural(b.Source.Path, a.Source.Path):
				return 1
			}
			return cmp.Compare(a.Source.CueTrack, b.Source.CueTrack)
		}
	}
	slices.SortStableFunc(*list, func(x, y string) int {
		if desc {
			return compare(y, x)
		}
		return compare(x, y)
	})
	return nil
}

// FillSide appends, in Unassigned order, every pending (not set aside)
// Unassigned track that still fits the side, in one first-fit pass. It
// returns how many tracks were added. A locked side refuses.
func FillSide(l *project.Layout, cassetteID, side string) (int, error) {
	if cassetteID == "" {
		return 0, i18n.New("project.unknownCassette")
	}
	list, s, err := l.List(cassetteID, side)
	if err != nil {
		return 0, err
	}
	if s.Locked {
		return 0, i18n.New("project.sideLocked", side)
	}
	c := l.Cassette(cassetteID)
	tm := l.Timing.Normalize()
	dur := durations(l)
	ms := make([]int64, 0, len(*list))
	for _, id := range *list {
		ms = append(ms, dur[id])
	}
	var added []string
	for _, id := range Pending(*l) {
		next := append(ms, dur[id])
		if tape.Fits(c.Type, next, tm) {
			ms = next
			added = append(added, id)
		}
	}
	if len(added) == 0 {
		return 0, nil
	}
	return len(added), l.MoveTracks(added, project.Location{CassetteID: cassetteID, Side: side, Index: -1})
}
