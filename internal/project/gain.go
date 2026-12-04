package project

import "github.com/afrunt/digi2tape/internal/loudness"

// GainDB is the playback gain that brings the track to the project target,
// lowered so the peak stays at or below loudness.PeakCeiling; capped tells
// whether the ceiling limited it. It is 0 with normalization off and for a
// silent track.
func (n Normalize) GainDB(l Loudness) (gain float64, capped bool) {
	if !n.Enabled || l.Silent || l.Peak <= 0 {
		return 0, false
	}
	return loudness.NormalizeGain(l.LUFS, l.Peak, n.TargetLUFS)
}
