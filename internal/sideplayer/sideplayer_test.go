package sideplayer

import (
	"errors"
	"io"
	"math"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/afrunt/digi2tape/internal/audio"
	"github.com/afrunt/digi2tape/internal/testaudio"
)

// track writes a stereo 44.1/16 WAV whose samples are constant v.
func track(t *testing.T, frames int, v int32) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "t.wav")
	if err := testaudio.WriteWAV(p, 44100, 2, frames, func(int, int) int32 { return v }); err != nil {
		t.Fatal(err)
	}
	return p
}

func samples(b []byte) []int16 {
	out := make([]int16, len(b)/2)
	for i := range out {
		out[i] = int16(uint16(b[2*i]) | uint16(b[2*i+1])<<8)
	}
	return out
}

func readAll(t *testing.T, rd *Reader) []int16 {
	t.Helper()
	var all []byte
	buf := make([]byte, 999*frameBytes+2) // odd sizes exercise frame alignment
	for {
		n, err := rd.Read(buf)
		all = append(all, buf[:n]...)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	return samples(all)
}

func TestRendererLayoutAndBoundaries(t *testing.T) {
	a, b := track(t, 4410, 1000), track(t, 2205, -2000)
	r, err := NewRenderer([]Item{{ID: "a", Path: a}, {ID: "b", Path: b}}, 100, 50)
	if err != nil {
		t.Fatal(err)
	}
	lead, gap := int64(4410), int64(2205)
	if want := lead + 4410 + gap + 2205; r.Total() != want {
		t.Fatalf("total %d want %d", r.Total(), want)
	}
	s := readAll(t, r.Open(0))
	if int64(len(s)) != r.Total()*2 {
		t.Fatalf("rendered %d samples", len(s))
	}
	at := func(frame int64) int16 { return s[2*frame] }
	checks := map[int64]int16{0: 0, lead - 1: 0, lead: 1000, lead + 4409: 1000, lead + 4410: 0,
		lead + 4410 + gap - 1: 0, lead + 4410 + gap: -2000, r.Total() - 1: -2000}
	for f, want := range checks {
		if at(f) != want {
			t.Errorf("frame %d = %d, want %d", f, at(f), want)
		}
	}
	// Seeking into a gap and into a track.
	if s2 := readAll(t, r.Open(lead+4410+10)); len(s2) != len(s)-2*int(lead+4410+10) || s2[0] != 0 {
		t.Errorf("seek into gap")
	}
	if s3 := readAll(t, r.Open(lead+4410+gap+5)); s3[0] != -2000 {
		t.Errorf("seek into track: %d", s3[0])
	}
	p := r.Locate(lead + 4410 + 100)
	if p.Index != 0 || p.InTrack {
		t.Errorf("gap locate %+v", p)
	}
	p = r.Locate(lead + 2205)
	if p.Index != 0 || !p.InTrack || p.OffsetMs != 50 || p.TrackLeftMs != 50 {
		t.Errorf("track locate %+v", p)
	}
	if p := r.Locate(0); p.Index != -1 {
		t.Errorf("lead-in locate %+v", p)
	}
}

func TestRendererGainAndMissing(t *testing.T) {
	a := track(t, 44100, 10000)
	r, err := NewRenderer([]Item{{Path: a, GainDB: -6.0206}}, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	s := readAll(t, r.Open(0))
	var sum float64
	for _, v := range s {
		sum += float64(v)
	}
	if mean := sum / float64(len(s)); math.Abs(mean-5000) > 2 {
		t.Errorf("gain mean %v", mean)
	}
	if _, err := NewRenderer([]Item{{Path: a}, {Path: filepath.Join(t.TempDir(), "gone.wav")}}, 0, 0); err == nil {
		t.Error("missing file accepted")
	}
}

type fakeInhibitor struct {
	mu   sync.Mutex
	held int
	fail error
}

func (f *fakeInhibitor) Acquire(string) (func(), error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail != nil {
		return nil, f.fail
	}
	f.held++
	return func() { f.mu.Lock(); f.held--; f.mu.Unlock() }, nil
}

type events struct {
	mu       sync.Mutex
	ends     []bool
	endErr   error
	monitor  []error
	warnings []error
	ch       chan struct{}
}

func newEvents() *events { return &events{ch: make(chan struct{}, 8)} }

func (e *events) handlers() Handlers {
	return Handlers{
		OnEnd: func(_ Kind, finished bool, _ int64, err error) {
			e.mu.Lock()
			e.ends, e.endErr = append(e.ends, finished), err
			e.mu.Unlock()
			e.ch <- struct{}{}
		},
		OnMonitorStopped: func(err error) {
			e.mu.Lock()
			e.monitor = append(e.monitor, err)
			e.mu.Unlock()
			e.ch <- struct{}{}
		},
		OnWarning: func(err error) {
			e.mu.Lock()
			e.warnings = append(e.warnings, err)
			e.mu.Unlock()
			e.ch <- struct{}{}
		},
	}
}

func (e *events) wait(t *testing.T) {
	t.Helper()
	select {
	case <-e.ch:
	case <-time.After(2 * time.Second):
		t.Fatal("no event")
	}
}

func TestSessionPlaysToEnd(t *testing.T) {
	src := &audio.FakeSource{}
	inh := &fakeInhibitor{}
	ev := newEvents()
	s := NewSession(src, inh, ev.handlers())
	r, _ := NewRenderer([]Item{{Path: track(t, 4410, 500)}}, 0, 0)
	if err := s.Play(KindSide, r, 0, "deck"); err != nil {
		t.Fatal(err)
	}
	if inh.held != 1 {
		t.Fatal("sleep not inhibited")
	}
	out, _ := src.PullDevice("deck", 4410*frameBytes)
	if samples(out)[0] != 500 {
		t.Fatal("wrong audio")
	}
	if st := s.State(); st.PosMs != 100 || !st.Playing || st.Levels[0].PeakDB > -36 || st.Levels[0].PeakDB < -37 {
		t.Fatalf("state %+v", st)
	}
	_, _ = src.PullDevice("deck", 64)
	ev.wait(t)
	if len(ev.ends) != 1 || !ev.ends[0] || s.Playing() || inh.held != 0 {
		t.Fatalf("end %v playing %v held %d", ev.ends, s.Playing(), inh.held)
	}
	if s.State().Underruns != 0 {
		t.Fatal("underrun at the end counted")
	}
}

func TestPauseResumeSeek(t *testing.T) {
	src := &audio.FakeSource{}
	s := NewSession(src, nil, Handlers{})
	r, _ := NewRenderer([]Item{{Path: track(t, 44100, 7)}}, 0, 0)
	if err := s.Play(KindPreview, r, 0, ""); err != nil {
		t.Fatal(err)
	}
	defer s.Stop()
	_, _ = src.PullDevice("", 4410*frameBytes)
	_ = s.Pause()
	out, _ := src.PullDevice("", 4410*frameBytes)
	if samples(out)[0] != 0 || s.State().PosMs != 100 || !s.State().Paused {
		t.Fatal("pause advanced or played audio")
	}
	_ = s.Resume()
	if err := s.SeekTo(22050); err != nil {
		t.Fatal(err)
	}
	out, _ = src.PullDevice("", 441*frameBytes)
	if samples(out)[0] != 7 || s.State().PosMs != 510 {
		t.Fatalf("after seek pos %d", s.State().PosMs)
	}
	if s.State().Underruns != 0 {
		t.Fatal("seek counted as underrun")
	}
}

func TestMainLostAndBusy(t *testing.T) {
	src := &audio.FakeSource{}
	ev := newEvents()
	s := NewSession(src, nil, ev.handlers())
	r, _ := NewRenderer([]Item{{Path: track(t, 44100, 1)}}, 0, 0)
	if err := s.Play(KindSide, r, 0, "deck"); err != nil {
		t.Fatal(err)
	}
	if err := s.PlayTone("deck", DefaultToneHz, DefaultToneDBFS); err == nil {
		t.Fatal("second session allowed")
	}
	src.StopPlaybackDevice("deck")
	ev.wait(t)
	if len(ev.ends) != 1 || ev.ends[0] || ev.endErr == nil || s.Playing() {
		t.Fatalf("main loss not reported: %v %v", ev.ends, ev.endErr)
	}
}

func TestMonitor(t *testing.T) {
	src := &audio.FakeSource{}
	ev := newEvents()
	s := NewSession(src, nil, ev.handlers())
	r, _ := NewRenderer([]Item{{Path: track(t, 44100*3, 300)}}, 0, 0)
	if err := s.Play(KindSide, r, 0, "deck"); err != nil {
		t.Fatal(err)
	}
	defer s.Stop()
	if err := s.SetMonitor(true, "deck"); err == nil {
		t.Fatal("same device accepted")
	}
	// A monitor that fails to open leaves the main stream playing.
	src.PlaybackErrs = map[string]error{"bad": errors.New("boom")}
	if err := s.SetMonitor(true, "bad"); err == nil || !src.DeviceOpen("deck") {
		t.Fatal("monitor failure handling")
	}
	if err := s.SetMonitor(true, "phones"); err != nil {
		t.Fatal(err)
	}
	_, _ = src.PullDevice("deck", 441*frameBytes)
	out, _ := src.PullDevice("phones", 441*frameBytes)
	if samples(out)[0] != 300 {
		t.Fatalf("monitor did not mirror: %d", samples(out)[0])
	}
	// Losing the monitor stops only the monitor.
	src.StopPlaybackDevice("phones")
	ev.wait(t)
	if !s.Playing() || !src.DeviceOpen("deck") || s.State().Monitor {
		t.Fatal("monitor loss affected main")
	}
	// A monitor open that blocks never delays the main callback.
	gate := make(chan struct{})
	src.PlayGate = gate
	go func() { _ = s.SetMonitor(true, "slow") }()
	time.Sleep(20 * time.Millisecond)
	done := make(chan struct{})
	go func() { _, _ = src.PullDevice("deck", 441*frameBytes); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("main callback blocked by monitor open")
	}
	close(gate)
}

func TestUnderrunCounted(t *testing.T) {
	src := &audio.FakeSource{}
	s := NewSession(src, nil, Handlers{})
	r, _ := NewRenderer([]Item{{Path: track(t, 44100*5, 1)}}, 0, 0)
	if err := s.Play(KindSide, r, 0, ""); err != nil {
		t.Fatal(err)
	}
	defer s.Stop()
	// Pull more than the buffered 500 ms at once: the reader cannot keep up.
	_, _ = src.PullDevice("", 44100*2*frameBytes)
	if s.State().Underruns == 0 {
		t.Fatal("underrun not counted")
	}
}

func TestToneAndSleepWarning(t *testing.T) {
	src := &audio.FakeSource{}
	ev := newEvents()
	s := NewSession(src, &fakeInhibitor{fail: errors.New("nope")}, ev.handlers())
	if err := s.PlayTone("", DefaultToneHz, DefaultToneDBFS); err != nil {
		t.Fatal(err)
	}
	out, _ := src.PullDevice("", 44100*frameBytes/10)
	s.Stop()
	x := samples(out)
	cross, peak := 0, 0.0
	for i := 2; i < len(x); i += 2 {
		if (x[i-2] < 0) != (x[i] < 0) {
			cross++
		}
		peak = math.Max(peak, math.Abs(float64(x[i])))
	}
	if cross < 195 || cross > 205 {
		t.Errorf("tone crossings %d in 100 ms", cross)
	}
	if db := 20 * math.Log10(peak/32767); math.Abs(db-DefaultToneDBFS) > 0.1 {
		t.Errorf("tone level %.2f dBFS", db)
	}
	r, _ := NewRenderer([]Item{{Path: track(t, 4410, 1)}}, 0, 0)
	if err := s.Play(KindSide, r, 0, ""); err != nil {
		t.Fatal(err)
	}
	ev.wait(t)
	s.Stop()
	if len(ev.warnings) != 1 {
		t.Fatal("sleep failure not reported")
	}
}

func TestSwitchOutputKeepsPlaying(t *testing.T) {
	src := &audio.FakeSource{StopOnClose: true}
	ev := newEvents()
	s := NewSession(src, nil, ev.handlers())
	if err := s.SwitchOutput("b"); err == nil {
		t.Fatal("switch while idle accepted")
	}
	r, _ := NewRenderer([]Item{{Path: track(t, 4410*2, 9)}}, 0, 0)
	if err := s.Play(KindPreview, r, 0, "a"); err != nil {
		t.Fatal(err)
	}
	_, _ = src.PullDevice("a", 4410*frameBytes)
	_ = s.Pause()
	if err := s.SwitchOutput("a"); err != nil {
		t.Fatal(err)
	}
	if err := s.SwitchOutput("b"); err != nil {
		t.Fatal(err)
	}
	if src.DeviceOpen("a") || !src.DeviceOpen("b") || !s.Playing() {
		t.Fatal("stream not moved")
	}
	if st := s.State(); st.PosMs != 100 || !st.Paused {
		t.Fatalf("state lost %+v", st)
	}
	_ = s.Resume()
	out, _ := src.PullDevice("b", 4410*frameBytes)
	if samples(out)[0] != 9 || s.State().PosMs != 200 {
		t.Fatalf("pos %d", s.State().PosMs)
	}
	_, _ = src.PullDevice("b", 64)
	ev.wait(t)
	if len(ev.ends) != 1 || !ev.ends[0] {
		t.Fatalf("ends %v err %v", ev.ends, ev.endErr)
	}
}

func TestSwitchOutputFailure(t *testing.T) {
	src := &audio.FakeSource{}
	ev := newEvents()
	s := NewSession(src, nil, ev.handlers())
	r, _ := NewRenderer([]Item{{Path: track(t, 44100*3, 4)}}, 0, 0)
	if err := s.Play(KindPreview, r, 0, "a"); err != nil {
		t.Fatal(err)
	}
	src.PlaybackErrs = map[string]error{"bad": errors.New("boom")}
	if err := s.SwitchOutput("bad"); err == nil {
		t.Fatal("failure not reported")
	}
	if !src.DeviceOpen("a") || !s.Playing() {
		t.Fatal("did not fall back")
	}
	out, _ := src.PullDevice("a", 441*frameBytes)
	if samples(out)[0] != 4 {
		t.Fatal("no audio after fallback")
	}
	src.PlaybackErrs["a"] = errors.New("gone")
	if err := s.SwitchOutput("bad"); err == nil {
		t.Fatal("failure not reported")
	}
	ev.wait(t)
	if len(ev.ends) != 1 || ev.ends[0] || ev.endErr == nil || s.Playing() {
		t.Fatalf("not ended as output lost: %v %v", ev.ends, ev.endErr)
	}
}

func TestSwitchOutputStopsClashingMonitor(t *testing.T) {
	src := &audio.FakeSource{}
	ev := newEvents()
	s := NewSession(src, nil, ev.handlers())
	r, _ := NewRenderer([]Item{{Path: track(t, 44100*3, 4)}}, 0, 0)
	if err := s.Play(KindSide, r, 0, "deck"); err != nil {
		t.Fatal(err)
	}
	defer s.Stop()
	if err := s.SetMonitor(true, "phones"); err != nil {
		t.Fatal(err)
	}
	if err := s.SwitchOutput("phones"); err != nil {
		t.Fatal(err)
	}
	ev.wait(t)
	if len(ev.monitor) != 1 || s.State().Monitor {
		t.Fatalf("monitor not stopped: %v", ev.monitor)
	}
}

func TestToneFrequencyAndLevel(t *testing.T) {
	for _, tc := range []struct{ hz, dbfs float64 }{{400, -20}, {10000, 0}} {
		buf := make([]byte, 44100*frameBytes/10)
		if _, err := newTone(tc.hz, tc.dbfs).Read(buf); err != nil {
			t.Fatal(err)
		}
		x := samples(buf)
		cross, peak := 0, 0.0
		for i := 2; i < len(x); i += 2 {
			if (x[i-2] < 0) != (x[i] < 0) {
				cross++
			}
			peak = math.Max(peak, math.Abs(float64(x[i])))
		}
		want := int(tc.hz / 5) // two crossings per cycle in 100 ms
		if cross < want-want/20-2 || cross > want+want/20+2 {
			t.Errorf("%v Hz: %d crossings, want ~%d", tc.hz, cross, want)
		}
		if db := 20 * math.Log10(peak/32767); math.Abs(db-tc.dbfs) > 0.2 {
			t.Errorf("%v Hz: level %.2f dBFS", tc.hz, db)
		}
	}
	// Above full scale the tone clips instead of wrapping around.
	buf := make([]byte, 441*frameBytes)
	_, _ = newTone(1000, 6).Read(buf)
	x := samples(buf)
	top := int16(0)
	for i := 2; i < len(x); i += 2 {
		top = max(top, x[i])
		if d := int(x[i]) - int(x[i-2]); d > 20000 || d < -20000 {
			t.Fatalf("wrap-around at %d: %d -> %d", i, x[i-2], x[i])
		}
	}
	if top != math.MaxInt16 {
		t.Errorf("peak %d, want clipping at full scale", top)
	}
}

func TestRendererTrimAndFades(t *testing.T) {
	ramp := filepath.Join(t.TempDir(), "ramp.wav")
	if err := testaudio.WriteWAV(ramp, 44100, 2, 22050, func(i, _ int) int32 { return int32(i) }); err != nil {
		t.Fatal(err)
	}
	flat := track(t, 22050, 10000)
	r, err := NewRenderer([]Item{
		{ID: "r", Path: ramp, TrimStartMs: 100, TrimEndMs: 100},
		{ID: "f", Path: flat, TrimStartMs: 50, FadeInMs: 50, FadeOutMs: 100},
	}, 10, 20)
	if err != nil {
		t.Fatal(err)
	}
	lead, gap := MsToFrames(10), MsToFrames(20)
	n1, n2 := int64(22050-2*4410), int64(22050-2205)
	if r.Total() != lead+n1+gap+n2 {
		t.Fatalf("total %d", r.Total())
	}
	if r.TrackStart(1) != lead+n1+gap {
		t.Fatalf("track 1 start %d", r.TrackStart(1))
	}
	if p := r.Locate(lead + n1 - 1); p.Index != 0 || !p.InTrack || p.OffsetMs != FramesToMs(n1-1) {
		t.Fatalf("locate end of 0: %+v", p)
	}
	if p := r.Locate(lead + n1); p.Index != 0 || p.InTrack {
		t.Fatalf("locate gap: %+v", p)
	}
	all := readAll(t, r.Open(0))
	at := func(frame int64) int16 { return all[2*frame] }
	if at(lead) != 4410 || at(lead+n1-1) != 4410+int16(n1)-1 {
		t.Fatalf("trimmed range %d..%d", at(lead), at(lead+n1-1))
	}
	s2 := lead + n1 + gap
	fi, fo := MsToFrames(50), MsToFrames(100)
	abs := func(v int16) int16 { return max(v, -v) }
	if abs(at(s2)) > 1 || abs(at(s2+n2-1)) > 1 {
		t.Fatalf("fade endpoints %d %d", at(s2), at(s2+n2-1))
	}
	if v := at(s2 + fi/2); abs(v-5000) > 5 {
		t.Fatalf("fade-in midpoint %d", v)
	}
	if v := at(s2 + fi); v != 10000 {
		t.Fatalf("after fade-in %d", v)
	}
	if v := at(s2 + n2 - fo - 1); v != 10000 {
		t.Fatalf("before fade-out %d", v)
	}
	if v := at(s2 + n2 - fo/2); abs(v-5000) > 5 {
		t.Fatalf("fade-out midpoint %d", v)
	}
	// Seeking into a fade gives the same samples as playing through.
	for _, pos := range []int64{s2 + 123, s2 + n2 - fo + 77} {
		rd := r.Open(pos)
		buf := make([]byte, 8*frameBytes)
		if _, err := io.ReadFull(rd, buf); err != nil {
			t.Fatal(err)
		}
		rd.Close()
		for j, v := range samples(buf) {
			if j%2 == 0 && abs(v-at(pos+int64(j/2))) > 2 {
				t.Fatalf("seek %d frame %d: %d vs %d", pos, j/2, v, at(pos+int64(j/2)))
			}
		}
	}
}
