package main

import (
	"path/filepath"
	"testing"

	"github.com/afrunt/digi2tape/internal/project"
	"github.com/afrunt/digi2tape/internal/scan"
	"github.com/afrunt/digi2tape/internal/tape"
)

func TestMarkInProject(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.mp3")
	f := filepath.Join(dir, "album.flac")
	l := project.Layout{Tracks: []project.Track{
		{ID: "1", Source: project.Source{Path: a}},
		{ID: "2", Source: project.Source{Path: f, CueTrack: 2}},
	}}
	cs := []scan.Candidate{
		{Key: "a", Path: filepath.Join(dir, "x", "..", "a.mp3")},
		{Key: "b", Path: filepath.Join(dir, "b.mp3")},
		{Key: "f1", Path: f, CueTrack: 1},
		{Key: "f2", Path: f, CueTrack: 2},
		{Key: "bad", Path: a, Error: "broken"},
	}
	markInProject(cs, l)
	want := []bool{true, false, false, true, false}
	for i, c := range cs {
		if c.InProject != want[i] {
			t.Errorf("%s: inProject=%v", c.Key, c.InProject)
		}
	}
}

func TestPlaceImportedOnTargetSide(t *testing.T) {
	newLayout := func(locked bool) project.Layout {
		l := project.Layout{Tracks: []project.Track{{ID: "old", DurationMs: 1000}, {ID: "n1", DurationMs: 1000}, {ID: "n2", DurationMs: 1000}}}
		if _, err := l.AddCassette(tape.C60, ""); err != nil {
			t.Fatal(err)
		}
		l.Cassettes[0].Sides.B.TrackIDs = []string{"old"}
		l.Cassettes[0].Sides.B.Locked = locked
		l.Unassigned = []string{"n1", "n2"}
		return l
	}
	l := newLayout(false)
	added := l.Tracks[1:]
	placeImported(&l, added, &project.Location{CassetteID: l.Cassettes[0].ID, Side: "B"})
	if got := l.Cassettes[0].Sides.B.TrackIDs; len(got) != 3 || got[1] != "n1" || got[2] != "n2" || len(l.Unassigned) != 0 || len(l.Cassettes[0].Sides.A.TrackIDs) != 0 {
		t.Fatalf("target: %+v unassigned %v", l.Cassettes[0].Sides, l.Unassigned)
	}
	l = newLayout(true)
	placeImported(&l, added, &project.Location{CassetteID: l.Cassettes[0].ID, Side: "B"})
	if got := l.Cassettes[0].Sides.B.TrackIDs; len(got) != 1 || len(l.Cassettes[0].Sides.A.TrackIDs) != 2 {
		t.Fatalf("locked fallback: %+v", l.Cassettes[0].Sides)
	}
}
