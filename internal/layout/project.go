package layout

import (
	"github.com/afrunt/digi2tape/internal/project"
	"github.com/afrunt/digi2tape/internal/tape"
)

func durations(l *project.Layout) map[string]int64 {
	dur := make(map[string]int64, len(l.Tracks))
	for _, t := range l.Tracks {
		dur[t.ID] = t.DurationMs
	}
	return dur
}

// Apply redistributes a project layout in place: the tracks of all unlocked
// sides in board order, then the unassigned ones not set aside, fill the
// unlocked sides; whatever does not fit becomes unassigned after the
// set-aside tracks. It returns the too-long tracks.
func Apply(l *project.Layout) []string {
	in := Input{Dur: durations(l), Timing: l.Timing, Balance: l.BalanceSides}
	for _, c := range l.Cassettes {
		lc := Cassette{Type: c.Type}
		for i, s := range []project.Side{c.Sides.A, c.Sides.B} {
			lc.Sides[i] = Side{Locked: s.Locked, TrackIDs: s.TrackIDs}
			if !s.Locked {
				in.Order = append(in.Order, s.TrackIDs...)
			}
		}
		in.Cassettes = append(in.Cassettes, lc)
	}
	var aside []string
	for _, id := range l.Unassigned {
		if t := l.Track(id); t != nil && t.Aside {
			aside = append(aside, id)
		} else {
			in.Order = append(in.Order, id)
		}
	}
	out := Distribute(in)
	for i := range l.Cassettes {
		for si, key := range []string{"A", "B"} {
			s := l.Cassettes[i].Side(key)
			if !s.Locked {
				s.TrackIDs = append([]string{}, out.Cassettes[i].Sides[si].TrackIDs...)
			}
		}
	}
	l.Unassigned = append(append([]string{}, aside...), out.Leftover...)
	return out.TooLong
}

// TooLongIDs lists the tracks no cassette side can hold.
func TooLongIDs(l project.Layout) map[string]bool {
	out := map[string]bool{}
	tm := l.Timing.Normalize()
	for _, t := range l.Tracks {
		if TooLong(t.DurationMs, tm) {
			out[t.ID] = true
		}
	}
	return out
}

// SuggestFor suggests cassettes of type t for the unassigned tracks that are
// not set aside.
func SuggestFor(l project.Layout, t tape.Type) (count int, ok bool, minType tape.Type) {
	return Suggest(Pending(l), durations(&l), t, l.Timing)
}

// Pending lists the unassigned tracks waiting for a place: those not set aside.
func Pending(l project.Layout) []string {
	var out []string
	for _, id := range l.Unassigned {
		if t := l.Track(id); t != nil && !t.Aside {
			out = append(out, id)
		}
	}
	return out
}
