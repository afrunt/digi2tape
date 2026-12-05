package layout

import (
	"slices"
	"testing"

	"github.com/afrunt/digi2tape/internal/project"
	"github.com/afrunt/digi2tape/internal/tape"
)

func TestSortListStable(t *testing.T) {
	l := project.Layout{Tracks: []project.Track{
		{ID: "1", Title: "b", Artist: "X", DurationMs: 3, Source: project.Source{Path: "/m/track10.flac"}},
		{ID: "2", Title: "a", Artist: "y", DurationMs: 1, Source: project.Source{Path: "/m/track2.flac"}},
		{ID: "3", Title: "c", Artist: "x", DurationMs: 2, Source: project.Source{Path: "/m/album.flac", CueTrack: 2}},
		{ID: "4", Title: "d", Artist: "Y", DurationMs: 2, Source: project.Source{Path: "/m/album.flac", CueTrack: 1}},
	}, Unassigned: []string{"1", "2", "3", "4"}}
	check := func(key string, desc bool, want ...string) {
		t.Helper()
		if err := SortList(&l, "", "", key, desc); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(l.Unassigned, want) {
			t.Fatalf("%s desc=%v: %v", key, desc, l.Unassigned)
		}
	}
	check("title", false, "2", "1", "3", "4")
	check("artist", false, "1", "3", "2", "4") // stable for equal artists
	check("duration", true, "1", "3", "4", "2")
	check("source", false, "4", "3", "2", "1")
	if err := SortList(&l, "", "", "bogus", false); err == nil {
		t.Fatal("bad key accepted")
	}
	if _, err := l.AddCassette(tape.C46, ""); err != nil {
		t.Fatal(err)
	}
	l.Cassettes[0].Sides.A.Locked = true
	if err := SortList(&l, l.Cassettes[0].ID, "A", "title", false); err == nil {
		t.Fatal("sorted a locked side")
	}
}

func TestFillSide(t *testing.T) {
	min := int64(60_000)
	l := project.Layout{Timing: tape.DefaultTiming(), Tracks: []project.Track{
		{ID: "on", DurationMs: 10 * min},
		{ID: "big", DurationMs: 15 * min},
		{ID: "a", DurationMs: 5 * min},
		{ID: "aside", DurationMs: min, Aside: true},
		{ID: "b", DurationMs: 8 * min},
		{ID: "c", DurationMs: 1 * min},
	}, Unassigned: []string{"big", "a", "aside", "b", "c"}}
	if _, err := l.AddCassette(tape.C46, ""); err != nil { // 23 min per side
		t.Fatal(err)
	}
	c := l.Cassettes[0]
	l.Cassettes[0].Sides.A.TrackIDs = []string{"on"}
	n, err := FillSide(&l, c.ID, "A")
	if err != nil {
		t.Fatal(err)
	}
	got := l.Cassettes[0].Sides.A.TrackIDs
	if n != 2 || !slices.Equal(got, []string{"on", "a", "c"}) {
		t.Fatalf("n=%d side %v", n, got)
	}
	ms := []int64{}
	for _, id := range got {
		ms = append(ms, l.Track(id).DurationMs)
	}
	if !tape.Fits(c.Type, ms, l.Timing) {
		t.Fatal("over capacity")
	}
	if !slices.Equal(l.Unassigned, []string{"big", "aside", "b"}) {
		t.Fatalf("unassigned %v", l.Unassigned)
	}
	if n, err := FillSide(&l, c.ID, "A"); err != nil || n != 0 {
		t.Fatalf("second fill n=%d err=%v", n, err)
	}
	l.Cassettes[0].Sides.B.Locked = true
	if _, err := FillSide(&l, c.ID, "B"); err == nil {
		t.Fatal("filled a locked side")
	}
}

func TestLayoutUsesPlayLength(t *testing.T) {
	min := int64(60_000)
	l := project.Layout{Timing: tape.DefaultTiming(), Tracks: []project.Track{
		{ID: "a", DurationMs: 20 * min},
		{ID: "b", DurationMs: 20 * min, Trim: project.Trim{TrimEndMs: 18 * min}},
		{ID: "long", DurationMs: 70 * min, Trim: project.Trim{TrimStartMs: 50 * min}},
	}, Unassigned: []string{"a", "b", "long"}}
	if _, err := l.AddCassette(tape.C46, ""); err != nil { // 23 min per side
		t.Fatal(err)
	}
	if len(TooLongIDs(l)) != 0 {
		t.Fatalf("trimmed track counted as too long: %v", TooLongIDs(l))
	}
	Apply(&l)
	// a (20) + b (2 trimmed) fit side A; long (20 trimmed) goes to side B.
	if got := l.Cassettes[0].Sides.A.TrackIDs; !slices.Equal(got, []string{"a", "b"}) {
		t.Fatalf("side A %v", got)
	}
	if got := l.Cassettes[0].Sides.B.TrackIDs; !slices.Equal(got, []string{"long"}) {
		t.Fatalf("side B %v", got)
	}
	if n, ok, _ := SuggestFor(l, tape.C60); n != 0 || !ok {
		t.Fatalf("suggest %d %v", n, ok)
	}
}
