package project

import (
	"math"
	"testing"
)

func TestGainDB(t *testing.T) {
	on := Normalize{Enabled: true, TargetLUFS: -18}
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
	// Quiet track with plenty of headroom: full gain.
	if g, c := on.GainDB(Loudness{LUFS: -24, Peak: 0.25}); !near(g, 6) || c {
		t.Errorf("normal: %v %v", g, c)
	}
	// Peak at -6 dBFS allows only +5 dB before the -1 dBFS ceiling.
	if g, c := on.GainDB(Loudness{LUFS: -30, Peak: math.Pow(10, -6.0/20)}); !near(g, 5) || !c {
		t.Errorf("peak-limited: %v %v", g, c)
	}
	// Loud tracks are turned down.
	if g, _ := on.GainDB(Loudness{LUFS: -10, Peak: 1}); !near(g, -8) {
		t.Errorf("loud: %v", g)
	}
	if g, c := on.GainDB(Loudness{Silent: true}); g != 0 || c {
		t.Errorf("silent: %v %v", g, c)
	}
	off := Normalize{TargetLUFS: -18}
	if g, _ := off.GainDB(Loudness{LUFS: -30, Peak: 0.1}); g != 0 {
		t.Errorf("off: %v", g)
	}
}
