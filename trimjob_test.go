package main

import (
	"testing"

	"github.com/afrunt/digi2tape/internal/project"
	"github.com/afrunt/digi2tape/internal/testaudio"
)

// addTrack writes a 44.1/16 stereo track of frames to the project.
func addTrack(t *testing.T, p *project.Project, title string, frames int, sample func(i, ch int) int32) string {
	t.Helper()
	id, path, err := p.NewTrackID()
	if err != nil {
		t.Fatal(err)
	}
	if err := testaudio.WriteWAV(path, 44100, 2, frames, sample); err != nil {
		t.Fatal(err)
	}
	if err := p.AddTracks([]project.Track{{ID: id, Title: title, DurationMs: int64(frames) * 1000 / 44100}}, nil); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestTrimSilence(t *testing.T) {
	a, _, _ := previewApp(t)
	a.player.Stop()
	tone := testaudio.Sine(44100, 440, 0.5)
	// 1 s silence, 2 s tone, 0.5 s silence.
	padded := addTrack(t, a.proj, "Padded", 44100*7/2, func(i, ch int) int32 {
		if i < 44100 || i >= 3*44100 {
			return 0
		}
		return tone(i, ch)
	})
	silent := addTrack(t, a.proj, "Quiet", 44100*2, func(int, int) int32 { return 0 })
	if _, err := a.SetTrackTrim(padded, project.Trim{FadeOutMs: 500}); err != nil {
		t.Fatal(err)
	}
	d, err := a.DetectSilence(padded)
	if err != nil || d.Silent || d.TrimStartMs != 900 || d.TrimEndMs != 400 {
		t.Fatalf("detect %+v %v", d, err)
	}
	if d, _ := a.DetectSilence(silent); !d.Silent {
		t.Fatalf("silent %+v", d)
	}
	if got := a.proj.Layout().Track(padded).Trim; got.TrimStartMs != 0 {
		t.Fatal("DetectSilence changed the track")
	}

	r, err := a.TrimSilence([]string{padded, silent})
	if err != nil {
		t.Fatal(err)
	}
	if r.Trimmed != 1 || len(r.Messages) != 1 {
		t.Fatalf("result %d %v", r.Trimmed, r.Messages)
	}
	want := project.Trim{TrimStartMs: 900, TrimEndMs: 400, FadeOutMs: 500}
	if got := r.Project.Tracks[padded]; got.Trim != want || got.PlayMs != 3500-1300 {
		t.Fatalf("trim %+v play %d", got.Trim, got.PlayMs)
	}
	// A second run finds nothing new and records no undo step, so one undo
	// returns to the fade-only trim.
	if r, err := a.TrimSilence([]string{padded}); err != nil || r.Trimmed != 0 {
		t.Fatalf("second run %d %v", r.Trimmed, err)
	}
	if _, err := a.Undo(); err != nil {
		t.Fatal(err)
	}
	if got := a.proj.Layout().Track(padded).Trim; got != (project.Trim{FadeOutMs: 500}) {
		t.Fatalf("after undo %+v", got)
	}
}

func TestPreviewWithDialogTrim(t *testing.T) {
	a, _, _ := previewApp(t)
	id := addTrack(t, a.proj, "Long", 44100*3, func(int, int) int32 { return 1000 })
	if _, err := a.PreviewTrack(id, 0, &project.Trim{TrimStartMs: 2500}); err == nil {
		t.Fatal("invalid dialog trim accepted")
	}
	st, err := a.PreviewTrack(id, 500, &project.Trim{TrimStartMs: 1000})
	if err != nil {
		t.Fatal(err)
	}
	if st.TotalMs != 2000 || st.PosMs < 500 {
		t.Fatalf("state total %d pos %d", st.TotalMs, st.PosMs)
	}
	if got := a.proj.Layout().Track(id).Trim; got != (project.Trim{}) {
		t.Fatal("preview changed the saved trim")
	}
}
