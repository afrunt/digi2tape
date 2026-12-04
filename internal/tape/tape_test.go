package tape

import "testing"

func TestSideMs(t *testing.T) {
	want := map[Type]int64{C46: 23, C60: 30, C90: 45, C100: 50, C110: 55}
	for _, tt := range Types() {
		if !tt.Valid() || tt.SideMs() != want[tt]*60_000 {
			t.Errorf("%s: %d", tt, tt.SideMs())
		}
	}
	if Type("C120").Valid() || Type("x").SideMs() != 0 {
		t.Fatal("unknown type")
	}
}

func TestSideUsedAndFree(t *testing.T) {
	tm := Timing{LeadInMs: 10_000, GapMs: 3_000, TailMarginMs: 30_000}
	cases := []struct {
		tracks []int64
		used   int64
	}{
		{nil, 0},
		{[]int64{60_000}, 70_000},
		{[]int64{60_000, 120_000, 30_000}, 10_000 + 210_000 + 6_000},
	}
	for _, c := range cases {
		if got := SideUsedMs(c.tracks, tm); got != c.used {
			t.Errorf("%v: used %d want %d", c.tracks, got, c.used)
		}
	}
	if got := SideFreeMs(C46, 23*60_000, tm); got != -30_000 {
		t.Fatalf("negative free: %d", got)
	}
	if !Fits(C60, []int64{30*60_000 - 40_000}, tm) || Fits(C60, []int64{30*60_000 - 39_999}, tm) {
		t.Fatal("fit boundary")
	}
	if MaxTrackMs(C110, tm) != 55*60_000-40_000 {
		t.Fatal("max track")
	}
}

func TestTimingNormalize(t *testing.T) {
	got := Timing{LeadInMs: -1, GapMs: 99_999, TailMarginMs: 10 * 60_000}.Normalize()
	if got != (Timing{0, MaxGapMs, MaxTailMarginMs}) {
		t.Fatalf("%+v", got)
	}
}
