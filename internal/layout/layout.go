// Package layout distributes tracks onto cassette sides, keeping their order.
package layout

import "github.com/afrunt/digi2tape/internal/tape"

// Side is one side of a cassette.
type Side struct {
	Locked   bool
	TrackIDs []string
}

// Cassette is a cassette with sides A (0) and B (1).
type Cassette struct {
	Type  tape.Type
	Sides [2]Side
}

// Input is everything Distribute needs.
type Input struct {
	Cassettes []Cassette
	// Order lists the IDs of all tracks not on locked sides, in global order.
	Order  []string
	Dur    map[string]int64
	Timing tape.Timing
	// Balance splits each cassette's tracks evenly between its sides; when
	// false, side A is filled first and a track moves on only on overflow.
	Balance bool
}

// Output is the new layout of the cassettes.
type Output struct {
	Cassettes []Cassette
	// Leftover holds the tracks that did not fit, in order (TooLong included).
	Leftover []string
	// TooLong holds tracks longer than one side of the longest cassette.
	TooLong []string
}

// Longest is the cassette type with the longest sides.
const Longest = tape.C110

// TooLong reports whether a track cannot fit even one side of the longest cassette.
func TooLong(ms int64, tm tape.Timing) bool { return ms > tape.MaxTrackMs(Longest, tm) }

// Distribute fills the unlocked sides in order: each side takes the next
// tracks while they fit, and a track moves to the next side or cassette only
// when it would overflow the current one. With Input.Balance, the tracks a
// cassette took are then split evenly between its two sides. The fill stops at the first track that fits nowhere further on; it and all
// later tracks are left over. Too-long tracks never fit and are skipped.
func Distribute(in Input) Output {
	tm := in.Timing.Normalize()
	out := Output{Cassettes: make([]Cassette, len(in.Cassettes))}
	var queue []string
	for _, id := range in.Order {
		if TooLong(in.Dur[id], tm) {
			out.TooLong = append(out.TooLong, id)
		} else {
			queue = append(queue, id)
		}
	}
	for ci, c := range in.Cassettes {
		nc := Cassette{Type: c.Type}
		var free []int
		for s := 0; s < 2; s++ {
			if c.Sides[s].Locked {
				nc.Sides[s] = Side{Locked: true, TrackIDs: append([]string{}, c.Sides[s].TrackIDs...)}
			} else {
				nc.Sides[s] = Side{TrackIDs: []string{}}
				free = append(free, s)
			}
		}
		var seq []string
		for _, s := range free {
			var ms []int64
			for len(queue) > 0 {
				next := append(ms, in.Dur[queue[0]])
				if !tape.Fits(c.Type, next, tm) {
					break
				}
				ms = next
				nc.Sides[s].TrackIDs = append(nc.Sides[s].TrackIDs, queue[0])
				seq = append(seq, queue[0])
				queue = queue[1:]
			}
		}
		if in.Balance && len(free) == 2 {
			k := balance(seq, in.Dur, c.Type, tm)
			nc.Sides[0].TrackIDs = append([]string{}, seq[:k]...)
			nc.Sides[1].TrackIDs = append([]string{}, seq[k:]...)
		}
		out.Cassettes[ci] = nc
	}
	// Leftovers keep the global order, with too-long tracks in their places.
	placed := map[string]bool{}
	for _, c := range out.Cassettes {
		for _, s := range c.Sides {
			for _, id := range s.TrackIDs {
				placed[id] = true
			}
		}
	}
	for _, id := range in.Order {
		if !placed[id] {
			out.Leftover = append(out.Leftover, id)
		}
	}
	return out
}

// balance returns the split point of seq between sides A and B that fits both
// sides with the smallest difference in used time; the first such point wins.
func balance(seq []string, dur map[string]int64, t tape.Type, tm tape.Timing) int {
	ms := make([]int64, len(seq))
	for i, id := range seq {
		ms[i] = dur[id]
	}
	best, bestDiff := -1, int64(-1)
	for k := 0; k <= len(ms); k++ {
		if !tape.Fits(t, ms[:k], tm) || !tape.Fits(t, ms[k:], tm) {
			continue
		}
		d := tape.SideUsedMs(ms[:k], tm) - tape.SideUsedMs(ms[k:], tm)
		if d < 0 {
			d = -d
		}
		if best < 0 || d < bestDiff {
			best, bestDiff = k, d
		}
	}
	if best < 0 {
		return len(seq)
	}
	return best
}

// Suggest reports how many cassettes of type t, appended empty, would hold the
// left-over tracks (too-long ones are ignored). When a track is longer than one
// side of t, ok is false and minType is the smallest type that fits every
// track; count is then given for minType.
func Suggest(left []string, dur map[string]int64, t tape.Type, tm tape.Timing) (count int, ok bool, minType tape.Type) {
	tm = tm.Normalize()
	var ids []string
	var longest int64
	for _, id := range left {
		if TooLong(dur[id], tm) {
			continue
		}
		ids = append(ids, id)
		longest = max(longest, dur[id])
	}
	if len(ids) == 0 {
		return 0, true, t
	}
	ok, minType = true, t
	if longest > tape.MaxTrackMs(t, tm) {
		ok = false
		for _, c := range tape.Types() {
			if longest <= tape.MaxTrackMs(c, tm) {
				minType = c
				break
			}
		}
	}
	for n := 1; n <= len(ids); n++ {
		cs := make([]Cassette, n)
		for i := range cs {
			cs[i].Type = minType
		}
		if len(Distribute(Input{Cassettes: cs, Order: ids, Dur: dur, Timing: tm}).Leftover) == 0 {
			return n, ok, minType
		}
	}
	return len(ids), ok, minType
}
