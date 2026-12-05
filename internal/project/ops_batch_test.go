package project

import (
	"slices"
	"testing"

	"github.com/afrunt/digi2tape/internal/tape"
)

func batchLayout(t *testing.T) Layout {
	t.Helper()
	l := Layout{}
	for _, id := range []string{"u1", "u2", "a1", "a2", "b1", "c1"} {
		l.Tracks = append(l.Tracks, Track{ID: id, DurationMs: 1000})
	}
	for i := 0; i < 2; i++ {
		if _, err := l.AddCassette(tape.C60, ""); err != nil {
			t.Fatal(err)
		}
	}
	l.Unassigned = []string{"u1", "u2"}
	l.Cassettes[0].Sides.A.TrackIDs = []string{"a1", "a2"}
	l.Cassettes[0].Sides.B.TrackIDs = []string{"b1"}
	l.Cassettes[1].Sides.A.TrackIDs = []string{"c1"}
	return l
}

func TestMoveTracksKeepsBoardOrder(t *testing.T) {
	l := batchLayout(t)
	c2 := l.Cassettes[1].ID
	// Given out of order: the board order (Unassigned, then A, then B) wins.
	if err := l.MoveTracks([]string{"b1", "u2", "a1"}, Location{CassetteID: c2, Side: "A", Index: 0}); err != nil {
		t.Fatal(err)
	}
	if got := l.Cassettes[1].Sides.A.TrackIDs; !slices.Equal(got, []string{"u2", "a1", "b1", "c1"}) {
		t.Fatalf("target %v", got)
	}
	if !slices.Equal(l.Unassigned, []string{"u1"}) || !slices.Equal(l.Cassettes[0].Sides.A.TrackIDs, []string{"a2"}) || len(l.Cassettes[0].Sides.B.TrackIDs) != 0 {
		t.Fatalf("sources %v %+v", l.Unassigned, l.Cassettes[0].Sides)
	}
}

func TestMoveTracksWithinListAndAside(t *testing.T) {
	l := batchLayout(t)
	c1 := l.Cassettes[0].ID
	l.Cassettes[0].Sides.A.TrackIDs = []string{"a1", "a2", "u1"}
	l.Unassigned = []string{"u2"}
	// Index counts after the moved ids are removed: [a2] -> insert at 1.
	if err := l.MoveTracks([]string{"a1", "u1"}, Location{CassetteID: c1, Side: "A", Index: 1}); err != nil {
		t.Fatal(err)
	}
	if got := l.Cassettes[0].Sides.A.TrackIDs; !slices.Equal(got, []string{"a2", "a1", "u1"}) {
		t.Fatalf("got %v", got)
	}
	if err := l.MoveTracks([]string{"a2", "u2"}, Location{Index: -1}); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(l.Unassigned, []string{"u2", "a2"}) || !l.Track("a2").Aside || l.Track("u2").Aside {
		t.Fatalf("aside: %v a2=%v u2=%v", l.Unassigned, l.Track("a2").Aside, l.Track("u2").Aside)
	}
}

func TestBatchOpsRefuseLocked(t *testing.T) {
	l := batchLayout(t)
	l.Cassettes[0].Sides.B.Locked = true
	before := l.clone()
	if err := l.MoveTracks([]string{"u1", "b1"}, Location{Index: -1}); err == nil {
		t.Fatal("moved from a locked side")
	}
	if err := l.MoveTracks([]string{"u1"}, Location{CassetteID: l.Cassettes[0].ID, Side: "B"}); err == nil {
		t.Fatal("moved to a locked side")
	}
	if err := l.RemoveTracks([]string{"u1", "b1"}); err == nil {
		t.Fatal("removed from a locked side")
	}
	if !slices.Equal(l.Unassigned, before.Unassigned) || len(l.Tracks) != len(before.Tracks) {
		t.Fatal("refused op changed the layout")
	}
	if err := l.UnassignTracks([]string{"u1", "a1", "c1"}); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(l.Unassigned, []string{"u1", "u2", "a1", "c1"}) {
		t.Fatalf("unassign %v", l.Unassigned)
	}
	if err := l.RemoveTracks([]string{"u2", "a2"}); err != nil {
		t.Fatal(err)
	}
	if l.Track("u2") != nil || l.Track("a2") != nil || len(l.Cassettes[0].Sides.A.TrackIDs) != 0 {
		t.Fatal("remove")
	}
	if err := l.MoveTracks([]string{"nope"}, Location{}); err == nil {
		t.Fatal("unknown id accepted")
	}
}
