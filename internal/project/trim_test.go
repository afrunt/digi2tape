package project

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/afrunt/digi2tape/internal/i18n"
)

func TestSetTrackTrimValidates(t *testing.T) {
	l := batchLayout(t) // 1 s tracks
	l.Tracks[0].DurationMs = 10_000
	ok := Trim{TrimStartMs: 2000, TrimEndMs: 3000, FadeInMs: 1000, FadeOutMs: 4000}
	if err := l.SetTrackTrim("u1", ok); err != nil {
		t.Fatal(err)
	}
	if tr := l.Track("u1"); tr.PlayMs() != 5000 || !tr.Trimmed() {
		t.Fatalf("play %d trimmed %v", tr.PlayMs(), tr.Trimmed())
	}
	for key, tr := range map[string]Trim{
		"project.trimNegative": {FadeInMs: -1},
		"project.trimTooShort": {TrimStartMs: 5000, TrimEndMs: 4500},
		"project.fadeTooLong":  {TrimStartMs: 5000, FadeInMs: 3000, FadeOutMs: 2001},
	} {
		if err := l.SetTrackTrim("u1", tr); i18n.KeyOf(err) != key {
			t.Errorf("%+v: got %v, want %s", tr, err, key)
		}
	}
	if l.Track("u1").Trim != ok {
		t.Fatal("rejected trim applied")
	}
	l.Cassettes[0].Sides.A.Locked = true
	if err := l.SetTrackTrim("a1", Trim{}); i18n.KeyOf(err) != "project.sideLocked" {
		t.Fatalf("locked: %v", err)
	}
	if err := l.SetTrackTrim("nope", Trim{}); i18n.KeyOf(err) != "project.unknownTrack" {
		t.Fatalf("unknown: %v", err)
	}
	if err := l.SetTrackTrim("u1", Trim{}); err != nil || l.Track("u1").Trimmed() {
		t.Fatalf("reset: %v", err)
	}
}

func TestTrimRoundTripAndOldDescriptor(t *testing.T) {
	p := newProject(t)
	id := importTrack(t, p, "Song", 10_000)
	path := filepath.Join(p.Dir(), DescriptorName)
	if err := p.Save(); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	if strings.Contains(string(b), "trimStartMs") {
		t.Fatal("untrimmed track writes trim fields")
	}
	tr := Trim{TrimStartMs: 1500, FadeOutMs: 2000}
	if err := p.Edit(func(l *Layout) error { return l.SetTrackTrim(id, tr) }); err != nil {
		t.Fatal(err)
	}
	if err := p.Save(); err != nil {
		t.Fatal(err)
	}
	q, err := Open(p.Dir())
	if err != nil {
		t.Fatal(err)
	}
	l := q.Layout()
	if got := l.Track(id); got.Trim != tr || got.PlayMs() != 8500 {
		t.Fatalf("reopened %+v", got)
	}
	if ms := l.TrackMs([]string{id}); ms[0] != 8500 {
		t.Fatalf("TrackMs %v", ms)
	}
	var m map[string]any
	b, _ = os.ReadFile(path)
	_ = json.Unmarshal(b, &m)
	if m["schemaVersion"] != float64(1) {
		t.Fatalf("schema %v", m["schemaVersion"])
	}
}
