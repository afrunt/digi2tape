package layout

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/afrunt/digi2tape/internal/project"
	"github.com/afrunt/digi2tape/internal/tape"
)

const min int64 = 60_000

// tracks builds IDs t1..tn with the given lengths in ms.
func tracks(ms ...int64) ([]string, map[string]int64) {
	ids := make([]string, len(ms))
	dur := map[string]int64{}
	for i, d := range ms {
		ids[i] = fmt.Sprintf("t%d", i+1)
		dur[ids[i]] = d
	}
	return ids, dur
}

func cassettes(ts ...tape.Type) []Cassette {
	cs := make([]Cassette, len(ts))
	for i, t := range ts {
		cs[i].Type = t
	}
	return cs
}

func sides(c Cassette) [2][]string { return [2][]string{c.Sides[0].TrackIDs, c.Sides[1].TrackIDs} }

// Fixed timing, independent of the defaults: 10 s lead-in, 3 s gaps, 30 s tail.
var tm = tape.Timing{LeadInMs: 10_000, GapMs: 3_000, TailMarginMs: 30_000}

func TestExactFitAndOverflowByOne(t *testing.T) {
	// A C46 side is 23 min; two tracks fill it exactly with lead-in, one gap and the tail.
	half := (23*min - 43_000) / 2
	ids, dur := tracks(half, half, half, half)
	out := Distribute(Input{Cassettes: cassettes(tape.C46), Order: ids, Dur: dur, Timing: tm})
	if got := sides(out.Cassettes[0]); !reflect.DeepEqual(got, [2][]string{{"t1", "t2"}, {"t3", "t4"}}) || out.Leftover != nil {
		t.Fatalf("exact fit: %v left %v", got, out.Leftover)
	}
	ids, dur = tracks(half, half, half, half+1)
	out = Distribute(Input{Cassettes: cassettes(tape.C46), Order: ids, Dur: dur, Timing: tm})
	if !reflect.DeepEqual(out.Leftover, []string{"t4"}) {
		t.Fatalf("overflow: %v left %v", sides(out.Cassettes[0]), out.Leftover)
	}
}

func TestStrictOrder(t *testing.T) {
	ids, dur := tracks(20*min, 20*min, 5*min)
	out := Distribute(Input{Cassettes: cassettes(tape.C46), Order: ids, Dur: dur, Timing: tm})
	if got := sides(out.Cassettes[0]); !reflect.DeepEqual(got, [2][]string{{"t1"}, {"t2"}}) || !reflect.DeepEqual(out.Leftover, []string{"t3"}) {
		t.Fatalf("got %v left %v", got, out.Leftover)
	}
}

func TestTooLong(t *testing.T) {
	limit := tape.MaxTrackMs(tape.C110, tm)
	if TooLong(limit, tm) || !TooLong(limit+1, tm) {
		t.Fatal("too-long boundary must include lead-in and tail margin")
	}
	ids, dur := tracks(5*min, limit+1, 5*min)
	out := Distribute(Input{Cassettes: cassettes(tape.C60), Order: ids, Dur: dur, Timing: tm})
	if !reflect.DeepEqual(out.TooLong, []string{"t2"}) || !reflect.DeepEqual(out.Leftover, []string{"t2"}) {
		t.Fatalf("too long %v left %v", out.TooLong, out.Leftover)
	}
	if got := sides(out.Cassettes[0]); len(got[0])+len(got[1]) != 2 {
		t.Fatalf("too-long track stopped the fill: %v", got)
	}
}

func TestLockedSides(t *testing.T) {
	cs := cassettes(tape.C60, tape.C60, tape.C60)
	cs[0].Sides[1] = Side{Locked: true, TrackIDs: []string{"x"}}
	cs[1].Sides = [2]Side{{Locked: true, TrackIDs: []string{"y"}}, {Locked: true, TrackIDs: []string{"z"}}}
	ids, dur := tracks(20*min, 20*min, 20*min)
	out := Distribute(Input{Cassettes: cs, Order: ids, Dur: dur, Timing: tm})
	want := [][2][]string{{{"t1"}, {"x"}}, {{"y"}, {"z"}}, {{"t2"}, {"t3"}}}
	for i, w := range want {
		if got := sides(out.Cassettes[i]); !reflect.DeepEqual(got, w) {
			t.Fatalf("cassette %d: %v, want %v", i, got, w)
		}
	}
	if !out.Cassettes[0].Sides[1].Locked || out.Leftover != nil {
		t.Fatal("lock lost or leftovers")
	}
}

func TestEmpty(t *testing.T) {
	out := Distribute(Input{Timing: tm})
	if len(out.Cassettes) != 0 || out.Leftover != nil {
		t.Fatalf("%+v", out)
	}
	ids, dur := tracks(min, min)
	out = Distribute(Input{Order: ids, Dur: dur, Timing: tm})
	if !reflect.DeepEqual(out.Leftover, ids) {
		t.Fatalf("no cassettes: %v", out.Leftover)
	}
	out = Distribute(Input{Cassettes: cassettes(tape.C90), Timing: tm})
	if got := sides(out.Cassettes[0]); len(got[0]) != 0 || len(got[1]) != 0 {
		t.Fatalf("%v", got)
	}
}

func TestFillFirstByDefault(t *testing.T) {
	// Side A takes tracks until the next one would overflow it.
	ids, dur := tracks(10*min, 10*min, 3*min, 10*min, 7*min, 5*min)
	out := Distribute(Input{Cassettes: cassettes(tape.C90), Order: ids, Dur: dur, Timing: tm})
	want := [2][]string{{"t1", "t2", "t3", "t4", "t5"}, {"t6"}}
	if got := sides(out.Cassettes[0]); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestRebalance(t *testing.T) {
	// Greedy fill gives 40 min on A and 5 on B; balancing gives 23 and 22.
	ids, dur := tracks(10*min, 10*min, 3*min, 10*min, 7*min, 5*min)
	out := Distribute(Input{Cassettes: cassettes(tape.C90), Order: ids, Dur: dur, Timing: tm, Balance: true})
	want := [2][]string{{"t1", "t2", "t3"}, {"t4", "t5", "t6"}}
	if got := sides(out.Cassettes[0]); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	// Deterministic.
	again := Distribute(Input{Cassettes: cassettes(tape.C90), Order: ids, Dur: dur, Timing: tm, Balance: true})
	if !reflect.DeepEqual(again, out) {
		t.Fatal("not deterministic")
	}
}

func TestSuggest(t *testing.T) {
	ids, dur := tracks(20*min, 20*min, 20*min, 20*min, 20*min)
	if n, ok, mt := Suggest(ids, dur, tape.C60, tm); n != 3 || !ok || mt != tape.C60 {
		t.Fatalf("C60: %d %v %s", n, ok, mt)
	}
	if n, ok, _ := Suggest(ids, dur, tape.C90, tm); n != 2 || !ok {
		t.Fatalf("C90: %d %v", n, ok)
	}
	ids, dur = tracks(40*min, 5*min)
	if n, ok, mt := Suggest(ids, dur, tape.C60, tm); ok || mt != tape.C90 || n != 1 {
		t.Fatalf("too small: %d %v %s", n, ok, mt)
	}
	ids, dur = tracks(tape.MaxTrackMs(tape.C110, tm) + 1)
	if n, ok, _ := Suggest(ids, dur, tape.C60, tm); n != 0 || !ok {
		t.Fatalf("too long only: %d %v", n, ok)
	}
}

func TestApplyProjectLayout(t *testing.T) {
	l := project.DefaultLayout()
	for i, ms := range []int64{20 * min, 20 * min, 20 * min, 20 * min, 20 * min} {
		l.Tracks = append(l.Tracks, project.Track{ID: fmt.Sprintf("t%d", i+1), DurationMs: ms})
	}
	l.Unassigned = []string{"t3", "t4", "t5"}
	idA, _ := l.AddCassette(tape.C60, "")
	c := l.Cassette(idA)
	c.Sides.A.TrackIDs = []string{"t1"}
	c.Sides.B = project.Side{Locked: true, TrackIDs: []string{"t2"}}
	_, _ = l.AddCassette(tape.C60, "")
	Apply(&l)
	c0, c1 := l.Cassettes[0], l.Cassettes[1]
	if !reflect.DeepEqual(c0.Sides.A.TrackIDs, []string{"t1"}) || !reflect.DeepEqual(c0.Sides.B.TrackIDs, []string{"t2"}) ||
		!reflect.DeepEqual(c1.Sides.A.TrackIDs, []string{"t3"}) || !reflect.DeepEqual(c1.Sides.B.TrackIDs, []string{"t4"}) ||
		!reflect.DeepEqual(l.Unassigned, []string{"t5"}) {
		t.Fatalf("%+v %+v %v", c0.Sides, c1.Sides, l.Unassigned)
	}
	if n, ok, _ := SuggestFor(l, tape.C60); n != 1 || !ok {
		t.Fatalf("suggest %d %v", n, ok)
	}
}

func TestApplyHonorsBalanceSides(t *testing.T) {
	build := func(balance bool) project.Layout {
		l := project.DefaultLayout()
		l.BalanceSides = balance
		for i, ms := range []int64{10 * min, 10 * min, 3 * min, 10 * min, 7 * min, 5 * min} {
			id := fmt.Sprintf("t%d", i+1)
			l.Tracks = append(l.Tracks, project.Track{ID: id, DurationMs: ms})
			l.Unassigned = append(l.Unassigned, id)
		}
		_, _ = l.AddCassette(tape.C90, "")
		Apply(&l)
		return l
	}
	if a := build(false).Cassettes[0].Sides.A.TrackIDs; len(a) != 5 {
		t.Fatalf("fill-first: side A %v", a)
	}
	if a := build(true).Cassettes[0].Sides.A.TrackIDs; len(a) != 3 {
		t.Fatalf("balanced: side A %v", a)
	}
}

func TestApplyLeavesAsideTracks(t *testing.T) {
	l := project.DefaultLayout()
	for i := range 4 {
		l.Tracks = append(l.Tracks, project.Track{ID: fmt.Sprintf("t%d", i+1), DurationMs: 20 * min, Aside: i == 1 || i == 3})
	}
	l.Unassigned = []string{"t1", "t2", "t3", "t4"}
	_, _ = l.AddCassette(tape.C60, "")
	Apply(&l)
	c := l.Cassettes[0]
	if !reflect.DeepEqual(c.Sides.A.TrackIDs, []string{"t1"}) || !reflect.DeepEqual(c.Sides.B.TrackIDs, []string{"t3"}) ||
		!reflect.DeepEqual(l.Unassigned, []string{"t2", "t4"}) {
		t.Fatalf("%+v %v", c.Sides, l.Unassigned)
	}
	if n, _, _ := SuggestFor(l, tape.C60); n != 0 || len(Pending(l)) != 0 {
		t.Fatalf("set-aside tracks counted: %d %v", n, Pending(l))
	}
}
