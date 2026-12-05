package main

import (
	"testing"

	"github.com/afrunt/digi2tape/internal/project"
	"github.com/afrunt/digi2tape/internal/tape"
)

func TestExportCassettesMapsLayout(t *testing.T) {
	l := project.Layout{
		Tracks: []project.Track{{ID: "t1", Title: "One", Artist: "X", DurationMs: 61000}, {ID: "t2", Title: "Two", DurationMs: 1000}},
		Cassettes: []project.Cassette{{Label: "Mix", Type: tape.C90, Sides: project.Sides{
			A: project.Side{TrackIDs: []string{"t1", "gone"}},
			B: project.Side{TrackIDs: []string{"t2"}},
		}}},
		Unassigned: []string{"t3"},
	}
	got := exportCassettes(l)
	if len(got) != 1 || got[0].Minutes != 90 || got[0].Label != "Mix" {
		t.Fatalf("cassette: %+v", got)
	}
	if len(got[0].A) != 1 || got[0].A[0].Title != "One" || got[0].A[0].Artist != "X" || len(got[0].B) != 1 || got[0].B[0].Title != "Two" {
		t.Fatalf("sides: %+v", got[0])
	}
}
