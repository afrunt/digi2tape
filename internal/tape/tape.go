// Package tape defines the cassette types and the timing of a cassette side.
package tape

// Type is a cassette type such as "C90".
type Type string

// Supported cassette types.
const (
	C46  Type = "C46"
	C60  Type = "C60"
	C90  Type = "C90"
	C100 Type = "C100"
	C110 Type = "C110"
)

const minute = int64(60_000)

var sideMinutes = map[Type]int64{C46: 23, C60: 30, C90: 45, C100: 50, C110: 55}

// Types returns all supported types from the shortest to the longest.
func Types() []Type { return []Type{C46, C60, C90, C100, C110} }

// Largest is the longest supported type.
const Largest = C110

// Valid reports whether t is a supported type.
func (t Type) Valid() bool { _, ok := sideMinutes[t]; return ok }

// SideMs is the nominal length of one side in milliseconds (0 for an unknown type).
func (t Type) SideMs() int64 { return sideMinutes[t] * minute }

// Timing describes how a side is laid out on tape.
type Timing struct {
	// LeadInMs is silence before the first track, covering the leader tape.
	LeadInMs int64 `json:"leadInMs"`
	// GapMs is silence between tracks.
	GapMs int64 `json:"gapMs"`
	// TailMarginMs is kept free at the end of a side.
	TailMarginMs int64 `json:"tailMarginMs"`
}

// Limits of the timing values in milliseconds.
const (
	MaxLeadInMs     = 60_000
	MaxGapMs        = 30_000
	MaxTailMarginMs = 5 * 60_000
)

// DefaultTiming is used by new projects.
func DefaultTiming() Timing { return Timing{LeadInMs: 3_000, GapMs: 2_000, TailMarginMs: 10_000} }

// Normalize clamps every value into its allowed range.
func (t Timing) Normalize() Timing {
	t.LeadInMs = min(max(t.LeadInMs, 0), MaxLeadInMs)
	t.GapMs = min(max(t.GapMs, 0), MaxGapMs)
	t.TailMarginMs = min(max(t.TailMarginMs, 0), MaxTailMarginMs)
	return t
}

// SideUsedMs is the programme length of a side holding tracks of the given
// lengths: lead-in, the tracks and the gaps between them. An empty side uses 0.
func SideUsedMs(trackMs []int64, t Timing) int64 {
	if len(trackMs) == 0 {
		return 0
	}
	used := t.LeadInMs + t.GapMs*int64(len(trackMs)-1)
	for _, d := range trackMs {
		used += d
	}
	return used
}

// SideFreeMs is the time left on a side of type tt after used milliseconds
// and the tail margin; negative when the side is over capacity.
func SideFreeMs(tt Type, used int64, t Timing) int64 { return tt.SideMs() - used - t.TailMarginMs }

// Fits reports whether a side with the given track lengths fits type tt.
func Fits(tt Type, trackMs []int64, t Timing) bool {
	return SideFreeMs(tt, SideUsedMs(trackMs, t), t) >= 0
}

// MaxTrackMs is the longest single track a side of type tt can hold.
func MaxTrackMs(tt Type, t Timing) int64 { return tt.SideMs() - t.LeadInMs - t.TailMarginMs }
