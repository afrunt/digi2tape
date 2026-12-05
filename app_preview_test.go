package main

import (
	"path/filepath"
	"testing"

	"github.com/afrunt/digi2tape/internal/appdata"
	"github.com/afrunt/digi2tape/internal/audio"
	"github.com/afrunt/digi2tape/internal/project"
	"github.com/afrunt/digi2tape/internal/settings"
	"github.com/afrunt/digi2tape/internal/sideplayer"
	"github.com/afrunt/digi2tape/internal/tape"
	"github.com/afrunt/digi2tape/internal/testaudio"
)

// previewApp returns an App with an open project holding one cassette and one
// track, previewing that track on a fake output.
func previewApp(t *testing.T) (a *App, cassetteID, trackID string) {
	t.Helper()
	dir := appdata.Dir{Path: t.TempDir()}
	src := &audio.FakeSource{PlayDevs: []audio.Device{{ID: "out", Name: "Out", IsDefault: true}}}
	a = &App{data: dir, settings: settings.NewStore(dir), recents: project.NewRecents(dir), src: src}
	a.player = sideplayer.NewSession(src, nil, sideplayer.Handlers{OnEnd: a.playbackEnded})
	t.Cleanup(a.player.Stop)

	p, err := project.Create(filepath.Join(t.TempDir(), "proj"), "Mix")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	a.proj = p
	id, path, err := p.NewTrackID()
	if err != nil {
		t.Fatal(err)
	}
	if err := testaudio.WriteWAV(path, 44100, 2, 44100, func(int, int) int32 { return 100 }); err != nil {
		t.Fatal(err)
	}
	if err := p.AddTracks([]project.Track{{ID: id, Title: "One", DurationMs: 1000}}, nil); err != nil {
		t.Fatal(err)
	}
	v, err := a.AddCassette(tape.C60)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.PreviewTrack(id, 0, nil); err != nil {
		t.Fatal(err)
	}
	return a, v.Cassettes[0].ID, id
}

func TestBoardEditKeepsPreview(t *testing.T) {
	a, cid, id := previewApp(t)
	if err := a.player.Pause(); err != nil {
		t.Fatal(err)
	}
	for _, locked := range []bool{true, false} {
		if _, err := a.SetSideLocked(cid, "A", locked); err != nil {
			t.Fatal(err)
		}
		if got := a.previewTrackID(); got != id {
			t.Fatalf("locked=%v: preview %q, want %q still playing", locked, got, id)
		}
	}
	if st := a.player.State(); !st.Paused {
		t.Fatal("preview lost its pause")
	}
}

func TestRemovingPreviewedTrackStopsIt(t *testing.T) {
	a, _, id := previewApp(t)
	if _, err := a.RemoveTrack(id); err != nil {
		t.Fatal(err)
	}
	if a.player.Playing() {
		t.Fatal("preview of a removed track still plays")
	}
}

func TestSideItemsCarryTrimAndOutputTrim(t *testing.T) {
	a, cid, id := previewApp(t)
	if _, err := a.MoveTrack(id, project.Location{CassetteID: cid, Side: "A", Index: -1}); err != nil {
		t.Fatal(err)
	}
	tr := project.Trim{FadeInMs: 100, FadeOutMs: 200}
	if _, err := a.SetTrackTrim(id, tr); err != nil {
		t.Fatal(err)
	}
	items, _, err := a.sideItems(a.proj, cid, "A", -3.5)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].GainDB != -3.5 || items[0].FadeInMs != 100 || items[0].FadeOutMs != 200 {
		t.Fatalf("items %+v", items)
	}
}
