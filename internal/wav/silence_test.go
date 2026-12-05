package wav

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/afrunt/digi2tape/internal/testaudio"
)

func TestSilenceBoundsOnSynthesizedTrack(t *testing.T) {
	// 0.5 s silence, 1 s tone, 0.8 s silence.
	p := filepath.Join(t.TempDir(), "s.wav")
	tone := testaudio.Sine(44100, 1000, 0.5)
	if err := testaudio.WriteWAV(p, 44100, 2, 44100*23/10, func(i, ch int) int32 {
		if i < 22050 || i >= 22050+44100 {
			return 0
		}
		return tone(i, ch)
	}); err != nil {
		t.Fatal(err)
	}
	env, err := Envelope(context.Background(), p, 10)
	if err != nil {
		t.Fatal(err)
	}
	start, end, silent := SilenceBounds(env, 10, 2300, -50, 100)
	if silent || start != 400 || end != 700 {
		t.Fatalf("start %d end %d silent %v", start, end, silent)
	}
	// Padding never goes past the file ends.
	if s, e, _ := SilenceBounds(env, 10, 2300, -50, 1000); s != 0 || e != 0 {
		t.Fatalf("padded %d %d", s, e)
	}
}

func TestSilenceBoundsSilent(t *testing.T) {
	p := filepath.Join(t.TempDir(), "z.wav")
	if err := testaudio.WriteWAV(p, 44100, 2, 4410, func(int, int) int32 { return 0 }); err != nil {
		t.Fatal(err)
	}
	env, err := Envelope(context.Background(), p, 10)
	if err != nil {
		t.Fatal(err)
	}
	if s, e, silent := SilenceBounds(env, 10, 100, -50, 100); !silent || s != 0 || e != 0 {
		t.Fatalf("got %d %d %v", s, e, silent)
	}
}
