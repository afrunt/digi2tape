package project

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/afrunt/digi2tape/internal/tape"
)

func newProject(t *testing.T) *Project {
	t.Helper()
	p, err := Create(filepath.Join(t.TempDir(), "proj"), "Summer mix")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// importTrack stages a fake WAV and adds it as a track.
func importTrack(t *testing.T, p *Project, title string, ms int64) string {
	t.Helper()
	id, path, err := p.NewTrackID()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("RIFF"+title), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := p.AddTracks([]Track{{ID: id, Title: title, DurationMs: ms}}, nil); err != nil {
		t.Fatal(err)
	}
	return id
}

func exists(path string) bool { _, err := os.Stat(path); return err == nil }

func TestRoundTrip(t *testing.T) {
	p := newProject(t)
	a := importTrack(t, p, "one", 60_000)
	b := importTrack(t, p, "two", 90_000)
	var cid string
	if err := p.Edit(func(l *Layout) error {
		var err error
		cid, err = l.AddCassette(tape.C60, "Tape 1")
		if err != nil {
			return err
		}
		return l.MoveTrack(b, Location{CassetteID: cid, Side: "B"})
	}); err != nil {
		t.Fatal(err)
	}
	if err := p.Save(); err != nil {
		t.Fatal(err)
	}
	if exists(filepath.Join(p.Dir(), StagingDir)) {
		t.Fatal("staging not removed after save")
	}
	q, err := Open(p.Dir())
	if err != nil {
		t.Fatal(err)
	}
	if q.Dirty() || len(q.TakeNotices()) != 0 {
		t.Fatal("clean project reopened dirty")
	}
	l := q.Layout()
	if len(l.Tracks) != 2 || l.Track(a).Title != "one" || !slices.Equal(l.Unassigned, []string{a}) {
		t.Fatalf("tracks lost: %+v", l)
	}
	c := l.Cassette(cid)
	if c == nil || c.Type != tape.C60 || c.Label != "Tape 1" || !slices.Equal(c.Sides.B.TrackIDs, []string{b}) {
		t.Fatalf("cassette lost: %+v", c)
	}
	if q.TrackPath(a) != filepath.Join(p.Dir(), TracksDir, a+".wav") || !exists(q.TrackPath(a)) || q.Missing(a) {
		t.Fatal("track file not in tracks/")
	}
}

func TestUnknownFieldsKept(t *testing.T) {
	p := newProject(t)
	path := filepath.Join(p.Dir(), DescriptorName)
	var m map[string]any
	b, _ := os.ReadFile(path)
	_ = json.Unmarshal(b, &m)
	m["future"] = "x"
	b, _ = json.Marshal(m)
	_ = os.WriteFile(path, b, 0o644)
	q, err := Open(p.Dir())
	if err != nil {
		t.Fatal(err)
	}
	_ = q.Edit(func(l *Layout) error { _, err := l.AddCassette(tape.C90, ""); return err })
	if err := q.Save(); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(path)
	m = nil
	_ = json.Unmarshal(b, &m)
	if m["future"] != "x" {
		t.Fatal("unknown field dropped")
	}
}

func writeDescriptor(t *testing.T, dir string, d map[string]any) {
	t.Helper()
	_ = os.MkdirAll(filepath.Join(dir, TracksDir), 0o755)
	b, _ := json.Marshal(d)
	if err := os.WriteFile(filepath.Join(dir, DescriptorName), b, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRepairInvariant(t *testing.T) {
	dir := t.TempDir()
	side := func(ids ...string) map[string]any { return map[string]any{"trackIds": ids} }
	writeDescriptor(t, dir, map[string]any{
		"schemaVersion": 1, "name": "x",
		"tracks": []map[string]any{{"id": "t1"}, {"id": "t2"}, {"id": "t2"}, {"id": "t3"}},
		"cassettes": []map[string]any{{"id": "c1", "type": "C999",
			"sides": map[string]any{"A": side("t1", "t1", "ghost"), "B": side("t2")}}},
		"unassigned": []string{"t2"},
	})
	p, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !p.Dirty() || !slices.Contains(p.TakeNotices(), "project.repaired") {
		t.Fatal("repair not reported")
	}
	l := p.Layout()
	c := l.Cassette("c1")
	if len(l.Tracks) != 3 || c.Type != tape.C90 ||
		!slices.Equal(c.Sides.A.TrackIDs, []string{"t1"}) || !slices.Equal(c.Sides.B.TrackIDs, []string{"t2"}) ||
		!slices.Equal(l.Unassigned, []string{"t3"}) {
		t.Fatalf("bad repair: %+v", l)
	}
	for _, id := range []string{"t1", "t2", "t3"} {
		if !p.Missing(id) {
			t.Fatalf("%s should be missing", id)
		}
	}
}

func TestNewerSchemaRefused(t *testing.T) {
	dir := t.TempDir()
	writeDescriptor(t, dir, map[string]any{"schemaVersion": 2, "name": "x"})
	before, _ := os.ReadFile(filepath.Join(dir, DescriptorName))
	if _, err := Open(dir); err == nil {
		t.Fatal("newer schema opened")
	}
	after, _ := os.ReadFile(filepath.Join(dir, DescriptorName))
	if string(before) != string(after) {
		t.Fatal("descriptor modified")
	}
}

func TestOpenCleansStagingAndSweepsOrphans(t *testing.T) {
	p := newProject(t)
	keep := importTrack(t, p, "keep", 1000)
	if err := p.Save(); err != nil {
		t.Fatal(err)
	}
	importTrack(t, p, "crashed", 1000) // left in staging, never saved
	orphan := filepath.Join(p.Dir(), TracksDir, "orphan.wav")
	_ = os.WriteFile(orphan, []byte("x"), 0o644)
	q, err := Open(p.Dir())
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(q.TakeNotices(), "project.stagingCleaned") {
		t.Fatal("staging cleanup not reported")
	}
	if exists(filepath.Join(p.Dir(), StagingDir)) || exists(orphan) || !exists(q.TrackPath(keep)) {
		t.Fatal("sweep wrong")
	}
	if len(q.Layout().Tracks) != 1 {
		t.Fatal("unsaved import survived")
	}
}

func TestInterruptedSave(t *testing.T) {
	for _, step := range []int{1, 2} {
		p := newProject(t)
		old := importTrack(t, p, "old", 1000)
		if err := p.Save(); err != nil {
			t.Fatal(err)
		}
		_ = p.Edit(func(l *Layout) error { return l.RemoveTrack(old) })
		fresh := importTrack(t, p, "new", 1000)
		crash := errors.New("crash")
		saveHook = func(s int) error {
			if s == step {
				return crash
			}
			return nil
		}
		err := p.Save()
		saveHook = nil
		if !errors.Is(err, crash) {
			t.Fatalf("step %d: %v", step, err)
		}
		q, err := Open(p.Dir())
		if err != nil {
			t.Fatalf("step %d: not openable: %v", step, err)
		}
		l := q.Layout()
		if step == 1 {
			// The descriptor still names the old track; the moved new WAV is an orphan.
			if l.Track(old) == nil || l.Track(fresh) != nil || q.Missing(old) || exists(filepath.Join(p.Dir(), TracksDir, fresh+".wav")) {
				t.Fatalf("step 1: %+v", l)
			}
		} else {
			if l.Track(old) != nil || l.Track(fresh) == nil || q.Missing(fresh) || exists(filepath.Join(p.Dir(), TracksDir, old+".wav")) {
				t.Fatalf("step 2: %+v", l)
			}
		}
	}
}

func TestDeleteOnlyOnSave(t *testing.T) {
	p := newProject(t)
	id := importTrack(t, p, "x", 1000)
	_ = p.Save()
	path := p.TrackPath(id)
	_ = p.Edit(func(l *Layout) error { return l.RemoveTrack(id) })
	if !exists(path) {
		t.Fatal("deleted before save")
	}
	if err := p.Undo(); err != nil || p.Layout().Track(id) == nil {
		t.Fatal("undo of removal failed")
	}
	_ = p.Redo()
	_ = p.Save()
	if exists(path) {
		t.Fatal("not deleted on save")
	}
}

func TestUndoneImportDroppedOnSave(t *testing.T) {
	p := newProject(t)
	id := importTrack(t, p, "x", 1000)
	staged := p.TrackPath(id)
	_ = p.Undo()
	if !exists(staged) {
		t.Fatal("staged file removed by undo")
	}
	_ = p.Save()
	if exists(staged) || exists(filepath.Join(p.Dir(), TracksDir, id+".wav")) {
		t.Fatal("undone import kept")
	}
}

func TestDiscard(t *testing.T) {
	p := newProject(t)
	importTrack(t, p, "x", 1000)
	p.Discard()
	if p.Dirty() || len(p.Layout().Tracks) != 0 || exists(filepath.Join(p.Dir(), StagingDir)) || p.CanUndo() {
		t.Fatal("discard incomplete")
	}
}

func TestSaveAs(t *testing.T) {
	p := newProject(t)
	saved := importTrack(t, p, "saved", 1000)
	_ = p.Save()
	staged := importTrack(t, p, "staged", 1000)
	oldDir := p.Dir()
	if err := p.SaveAs(context.Background(), oldDir, "Copy", nil); err == nil {
		t.Fatal("same folder accepted")
	}
	dst := filepath.Join(t.TempDir(), "copy")
	var last int64
	if err := p.SaveAs(context.Background(), dst, "Copy", func(d, _ int64) { last = d }); err != nil {
		t.Fatal(err)
	}
	if last == 0 || p.Dir() != dst || p.Name() != "Copy" || p.Dirty() {
		t.Fatal("not switched to copy")
	}
	q, err := Open(dst)
	if err != nil || len(q.Layout().Tracks) != 2 || q.Missing(saved) || q.Missing(staged) {
		t.Fatalf("copy incomplete: %v", err)
	}
	o, _ := Open(oldDir)
	if len(o.Layout().Tracks) != 1 || exists(filepath.Join(oldDir, StagingDir)) {
		t.Fatal("old project changed")
	}
}

func TestSaveAsCancelled(t *testing.T) {
	p := newProject(t)
	importTrack(t, p, "x", 1000)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	dst := filepath.Join(t.TempDir(), "copy")
	if err := p.SaveAs(ctx, dst, "Copy", nil); err == nil || exists(dst) {
		t.Fatal("cancelled copy left behind")
	}
}

func TestCreateRefusesNonEmpty(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "x"), nil, 0o644)
	if _, err := Create(dir, "x"); err == nil {
		t.Fatal("non-empty folder accepted")
	}
	if _, err := Create(filepath.Join(dir, "y"), " "); err == nil {
		t.Fatal("empty name accepted")
	}
}

func TestEditOperationsUndoRedo(t *testing.T) {
	p := newProject(t)
	a := importTrack(t, p, "a", 1000)
	b := importTrack(t, p, "b", 1000)
	var cid string
	ops := []struct {
		name  string
		fn    func(l *Layout) error
		check func(l *Layout) bool
	}{
		{"add cassette", func(l *Layout) (err error) { cid, err = l.AddCassette(tape.C46, "T"); return },
			func(l *Layout) bool { return len(l.Cassettes) == 1 }},
		{"retype", func(l *Layout) error { return l.SetCassetteType(cid, tape.C110) },
			func(l *Layout) bool { return l.Cassette(cid).Type == tape.C110 }},
		{"label", func(l *Layout) error { return l.SetCassetteLabel(cid, " Mix ") },
			func(l *Layout) bool { return l.Cassette(cid).Label == "Mix" }},
		{"move a", func(l *Layout) error { return l.MoveTrack(a, Location{CassetteID: cid, Side: "A"}) },
			func(l *Layout) bool { return slices.Equal(l.Cassette(cid).Sides.A.TrackIDs, []string{a}) }},
		{"move b first", func(l *Layout) error { return l.MoveTrack(b, Location{CassetteID: cid, Side: "A", Index: 0}) },
			func(l *Layout) bool { return slices.Equal(l.Cassette(cid).Sides.A.TrackIDs, []string{b, a}) }},
		{"meta", func(l *Layout) error { return l.SetTrackMeta(a, "Title", "Artist") },
			func(l *Layout) bool { return l.Track(a).Title == "Title" && l.Track(a).Artist == "Artist" }},
		{"lock", func(l *Layout) error { return l.SetSideLocked(cid, "A", true) },
			func(l *Layout) bool { return l.Cassette(cid).Sides.A.Locked }},
		{"recorded", func(l *Layout) error { return l.MarkRecorded(cid, "A", time.Now()) },
			func(l *Layout) bool { return l.Cassette(cid).Sides.A.RecordedAt != nil }},
		{"not recorded", func(l *Layout) error { return l.MarkRecorded(cid, "A", time.Time{}) },
			func(l *Layout) bool { return l.Cassette(cid).Sides.A.RecordedAt == nil }},
		{"timing", func(l *Layout) error {
			l.SetTiming(tape.Timing{LeadInMs: 5000, GapMs: 2000, TailMarginMs: 0})
			return nil
		},
			func(l *Layout) bool { return l.Timing.LeadInMs == 5000 }},
		{"normalize", func(l *Layout) error { return l.SetNormalize(false, -20) },
			func(l *Layout) bool { return !l.Normalize.Enabled && l.Normalize.TargetLUFS == -20 }},
		{"unlock", func(l *Layout) error { return l.SetSideLocked(cid, "A", false) },
			func(l *Layout) bool { return !l.Cassette(cid).Sides.A.Locked }},
		{"remove track", func(l *Layout) error { return l.RemoveTrack(b) },
			func(l *Layout) bool { return l.Track(b) == nil && len(l.Cassette(cid).Sides.A.TrackIDs) == 1 }},
		{"remove cassette", func(l *Layout) error { return l.RemoveCassette(cid) },
			func(l *Layout) bool { return len(l.Cassettes) == 0 && slices.Equal(l.Unassigned, []string{a}) }},
	}
	for _, op := range ops {
		before := p.Layout()
		if err := p.Edit(op.fn); err != nil {
			t.Fatalf("%s: %v", op.name, err)
		}
		if l := p.Layout(); !op.check(&l) {
			t.Fatalf("%s: not applied", op.name)
		}
		_ = p.Undo()
		if bj, _ := json.Marshal(before); string(bj) != mustJSON(p.Layout()) {
			t.Fatalf("%s: undo did not restore", op.name)
		}
		_ = p.Redo()
		if l := p.Layout(); !op.check(&l) {
			t.Fatalf("%s: redo failed", op.name)
		}
	}
}

func mustJSON(v any) string { b, _ := json.Marshal(v); return string(b) }

func TestLockedSideRefusesMoves(t *testing.T) {
	p := newProject(t)
	a := importTrack(t, p, "a", 1000)
	var cid string
	_ = p.Edit(func(l *Layout) (err error) {
		cid, _ = l.AddCassette(tape.C60, "")
		_ = l.MoveTrack(a, Location{CassetteID: cid, Side: "A"})
		return l.SetSideLocked(cid, "A", true)
	})
	for _, fn := range []func(l *Layout) error{
		func(l *Layout) error { return l.MoveTrack(a, Location{}) },
		func(l *Layout) error { return l.RemoveTrack(a) },
		func(l *Layout) error { return l.UnassignTrack(a) },
	} {
		before := mustJSON(p.Layout())
		if err := p.Edit(fn); err == nil || mustJSON(p.Layout()) != before {
			t.Fatal("locked side changed")
		}
	}
	if err := p.Edit(func(l *Layout) error { return l.SetCassetteType(cid, "C1") }); err == nil {
		t.Fatal("bad type accepted")
	}
	if err := p.Edit(func(l *Layout) error { return l.SetNormalize(true, -40) }); err == nil {
		t.Fatal("bad target accepted")
	}
}

func TestSaveClearsHistory(t *testing.T) {
	p := newProject(t)
	importTrack(t, p, "a", 1000)
	_ = p.Save()
	if p.CanUndo() || p.CanRedo() {
		t.Fatal("history survived save")
	}
	if err := p.Undo(); err == nil {
		t.Fatal("undo after save")
	}
}

func TestBalanceSidesPersisted(t *testing.T) {
	p := newProject(t)
	if p.Layout().BalanceSides {
		t.Fatal("a new project must fill sides first")
	}
	if err := p.Edit(func(l *Layout) error { l.SetBalanceSides(true); return nil }); err != nil {
		t.Fatal(err)
	}
	if err := p.Save(); err != nil {
		t.Fatal(err)
	}
	q, err := Open(p.Dir())
	if err != nil {
		t.Fatal(err)
	}
	if !q.Layout().BalanceSides {
		t.Fatal("balanceSides lost on reopen")
	}
	// A descriptor written before the option existed reads as fill-first.
	path := filepath.Join(p.Dir(), DescriptorName)
	var m map[string]any
	b, _ := os.ReadFile(path)
	_ = json.Unmarshal(b, &m)
	delete(m, "balanceSides")
	b, _ = json.Marshal(m)
	_ = os.WriteFile(path, b, 0o644)
	if r, err := Open(p.Dir()); err != nil || r.Layout().BalanceSides {
		t.Fatalf("old descriptor: err %v", err)
	}
}

func TestUnassignTrackSetsAside(t *testing.T) {
	p := newProject(t)
	a := importTrack(t, p, "a", 1000)
	var cid string
	_ = p.Edit(func(l *Layout) (err error) {
		cid, _ = l.AddCassette(tape.C60, "")
		return l.MoveTrack(a, Location{CassetteID: cid, Side: "A"})
	})
	if err := p.Edit(func(l *Layout) error { return l.UnassignTrack(a) }); err != nil {
		t.Fatal(err)
	}
	l := p.Layout()
	if !slices.Equal(l.Unassigned, []string{a}) || !l.Track(a).Aside {
		t.Fatalf("not set aside: %v %+v", l.Unassigned, l.Track(a))
	}
	if err := p.Edit(func(l *Layout) error { return l.UnassignTrack(a) }); err == nil {
		t.Fatal("unassigned a track that is not on a side")
	}
	if err := p.Edit(func(l *Layout) error { return l.MoveTrack(a, Location{Index: 0}) }); err != nil || !p.Layout().Track(a).Aside {
		t.Fatal("reorder within Unassigned cleared the mark")
	}
	if err := p.Undo(); err != nil || !p.Layout().Track(a).Aside {
		t.Fatal("undo of the reorder")
	}
	if err := p.Undo(); err != nil || p.Layout().Track(a).Aside || len(p.Layout().Unassigned) != 0 {
		t.Fatal("undo did not put the track back on its side")
	}
	_ = p.Redo()
	if err := p.Edit(func(l *Layout) error { return l.MoveTrack(a, Location{CassetteID: cid, Side: "B"}) }); err != nil || p.Layout().Track(a).Aside {
		t.Fatal("move to a side kept the mark")
	}
}
