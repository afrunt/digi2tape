package sideplayer

import (
	"context"
	"io"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/afrunt/digi2tape/internal/audio"
	"github.com/afrunt/digi2tape/internal/i18n"
)

// Kind is what a session plays.
type Kind string

const (
	KindSide    Kind = "side"
	KindPreview Kind = "preview"
	KindTone    Kind = "tone"
)

// mainBufferMs is how far the reader runs ahead of the deck output.
const mainBufferMs = 500

// Inhibitor keeps the computer awake while a side plays.
type Inhibitor interface {
	Acquire(reason string) (release func(), err error)
}

// Handlers receive asynchronous events; each runs on its own goroutine.
type Handlers struct {
	// OnEnd reports the end of playback: finished at the end of the
	// programme, or err when the output device or a file failed. pos is the
	// programme position reached, in frames.
	OnEnd func(kind Kind, finished bool, pos int64, err error)
	// OnMonitorStopped reports that the monitor stopped on its own.
	OnMonitorStopped func(err error)
	// OnWarning reports a problem that does not stop playback.
	OnWarning func(err error)
}

type pcmReader interface {
	Read([]byte) (int, error)
	Close() error
}

// State is a snapshot of the session.
type State struct {
	Kind             Kind                 `json:"kind"`
	Playing          bool                 `json:"playing"`
	Paused           bool                 `json:"paused"`
	PosMs            int64                `json:"posMs"`
	TotalMs          int64                `json:"totalMs"`
	Position         Position             `json:"position"`
	Levels           []audio.ChannelLevel `json:"levels"`
	Underruns        uint64               `json:"underruns"`
	Monitor          bool                 `json:"monitor"`
	TrackID          string               `json:"trackId"`
	MonitorUnderruns uint64               `json:"monitorUnderruns"`
}

// Session plays one programme at a time to the main output.
type Session struct {
	src audio.Source
	inh Inhibitor
	h   Handlers
	mon *audio.Monitor

	// opMu serialises Play, Stop, Seek and monitor changes; the audio
	// callback never takes it.
	opMu sync.Mutex

	mu      sync.Mutex
	kind    Kind
	r       *Renderer
	ring    *audio.Ring
	stream  audio.Stream
	mainDev string
	monDev  string
	monOn   bool
	gen     uint64
	cancel  context.CancelFunc
	done    chan struct{}
	release func()
	trackID string

	// cbMu is held by the callback with TryLock and by Seek while it swaps
	// the reader, so the callback never waits.
	cbMu      sync.Mutex
	pos       atomic.Int64
	paused    atomic.Bool
	eof       atomic.Bool
	ending    atomic.Bool
	underruns atomic.Uint64
	readErr   atomic.Pointer[error]

	lvlMu   sync.Mutex
	lvlPeak [2]float64
	lvlSum  [2]float64
	lvlN    int
}

// NewSession creates an idle session. inh may be nil.
func NewSession(src audio.Source, inh Inhibitor, h Handlers) *Session {
	return &Session{src: src, inh: inh, h: h, mon: audio.NewMonitor(src, Format)}
}

// Playing reports whether something is playing (paused counts).
func (s *Session) Playing() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stream != nil
}

// Play starts a side or a single-track preview on the main device (empty ID:
// system default) from pos frames.
func (s *Session) Play(kind Kind, r *Renderer, pos int64, mainDev string) error {
	if r.Total() == 0 {
		return i18n.New("side.empty")
	}
	return s.start(kind, r, r.Open(pos), pos, mainDev)
}

// PlayTone plays a hz sine at dbfs until Stop.
func (s *Session) PlayTone(mainDev string, hz, dbfs float64) error {
	return s.start(KindTone, nil, newTone(hz, dbfs), 0, mainDev)
}

// SetTrackID records which track a preview plays, for State.
func (s *Session) SetTrackID(id string) {
	s.mu.Lock()
	s.trackID = id
	s.mu.Unlock()
}

func (s *Session) start(kind Kind, r *Renderer, rd pcmReader, pos int64, mainDev string) error {
	s.opMu.Lock()
	defer s.opMu.Unlock()
	s.mu.Lock()
	if s.stream != nil {
		s.mu.Unlock()
		rd.Close()
		return i18n.New("side.busy")
	}
	s.gen++
	gen := s.gen
	s.mu.Unlock()

	ring := audio.NewRing(Format.SampleRate*mainBufferMs/1000*frameBytes, frameBytes)
	s.pos.Store(pos)
	s.paused.Store(false)
	s.eof.Store(false)
	s.ending.Store(false)
	s.underruns.Store(0)
	s.readErr.Store(nil)
	prefill(ring, rd, &s.eof, &s.readErr)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go s.feed(ctx, done, ring, rd)

	s.mu.Lock()
	s.kind, s.r, s.ring, s.mainDev, s.cancel, s.done, s.trackID = kind, r, ring, mainDev, cancel, done, ""
	s.mu.Unlock()

	stream, err := s.src.OpenPlayback(mainDev, Format, s.fill(gen, ring), func() { s.mainStopped(gen) })
	if err != nil {
		cancel()
		<-done
		s.mu.Lock()
		s.r, s.ring, s.cancel, s.done = nil, nil, nil, nil
		s.mu.Unlock()
		return err
	}
	s.mu.Lock()
	s.stream = stream
	monOn, monDev := s.monOn, s.monDev
	s.mu.Unlock()

	if kind == KindSide && s.inh != nil {
		release, err := s.inh.Acquire("Recording a cassette side")
		if err != nil {
			s.warn(i18n.New("side.sleepFailed", err))
		} else {
			s.mu.Lock()
			s.release = release
			s.mu.Unlock()
		}
	}
	if monOn {
		if err := s.startMonitor(monDev); err != nil {
			s.mu.Lock()
			s.monOn = false
			s.mu.Unlock()
			s.monitorStopped(err)
		}
	}
	return nil
}

func prefill(ring *audio.Ring, rd pcmReader, eof *atomic.Bool, rerr *atomic.Pointer[error]) {
	buf := make([]byte, 4096*frameBytes)
	for ring.Free() >= len(buf) {
		n, err := rd.Read(buf)
		if n > 0 {
			ring.Write(buf[:n])
		}
		if err != nil {
			if err != io.EOF {
				rerr.Store(&err)
			}
			eof.Store(true)
			return
		}
	}
}

// feed keeps the ring full from the reader until cancelled or the end.
func (s *Session) feed(ctx context.Context, done chan struct{}, ring *audio.Ring, rd pcmReader) {
	defer close(done)
	defer rd.Close()
	if s.eof.Load() {
		return
	}
	buf := make([]byte, 4096*frameBytes)
	for ctx.Err() == nil {
		if ring.Free() < len(buf) {
			time.Sleep(5 * time.Millisecond)
			continue
		}
		n, err := rd.Read(buf)
		if n > 0 {
			ring.Write(buf[:n])
		}
		if err != nil {
			if err != io.EOF {
				s.readErr.Store(&err)
			}
			s.eof.Store(true)
			return
		}
	}
}

// fill is the main stream callback. It never blocks: it reads the ring,
// hands the frames to the monitor with a drop policy and updates the meters.
func (s *Session) fill(gen uint64, ring *audio.Ring) func(out []byte) {
	return func(out []byte) {
		if !s.cbMu.TryLock() {
			clear(out)
			return
		}
		defer s.cbMu.Unlock()
		if s.paused.Load() {
			clear(out)
			s.mon.Feed(out)
			return
		}
		eof := s.eof.Load()
		n := ring.Read(out)
		if n < len(out) && !eof {
			s.underruns.Add(1)
		}
		s.pos.Add(int64(n / frameBytes))
		s.meter(out[:n])
		s.mon.Feed(out)
		if eof && n < len(out) && ring.Len() == 0 && s.ending.CompareAndSwap(false, true) {
			go s.finish(gen)
		}
	}
}

func (s *Session) meter(b []byte) {
	if !s.lvlMu.TryLock() {
		return
	}
	for i := 0; i+frameBytes <= len(b); i += frameBytes {
		for c := 0; c < 2; c++ {
			v := math.Abs(float64(int16(uint16(b[i+2*c]) | uint16(b[i+2*c+1])<<8)))
			s.lvlPeak[c] = max(s.lvlPeak[c], v)
			s.lvlSum[c] += v * v
		}
		s.lvlN++
	}
	s.lvlMu.Unlock()
}

func (s *Session) levels() []audio.ChannelLevel {
	s.lvlMu.Lock()
	defer s.lvlMu.Unlock()
	out := make([]audio.ChannelLevel, 2)
	for c := range out {
		out[c] = audio.ChannelLevel{PeakDB: audio.SilenceDB, RMSDB: audio.SilenceDB}
		if s.lvlN > 0 {
			out[c].PeakDB = db(s.lvlPeak[c] / 32768)
			out[c].RMSDB = db(math.Sqrt(s.lvlSum[c]/float64(s.lvlN)) / 32768)
			out[c].Clip = s.lvlPeak[c] >= 32767
		}
	}
	s.lvlPeak, s.lvlSum, s.lvlN = [2]float64{}, [2]float64{}, 0
	return out
}

func db(x float64) float64 {
	if x <= 0 {
		return audio.SilenceDB
	}
	return max(20*math.Log10(x), audio.SilenceDB)
}

func (s *Session) finish(gen uint64) {
	kind, pos, ok := s.stopGen(gen)
	if !ok {
		return
	}
	var err error
	if p := s.readErr.Load(); p != nil {
		err = *p
	}
	if s.h.OnEnd != nil {
		s.h.OnEnd(kind, err == nil, pos, err)
	}
}

func (s *Session) mainStopped(gen uint64) {
	go func() {
		kind, pos, ok := s.stopGen(gen)
		if ok && s.h.OnEnd != nil {
			s.h.OnEnd(kind, false, pos, i18n.New("side.outputLost", fmtPos(pos)))
		}
	}()
}

func fmtPos(frames int64) string {
	sec := FramesToMs(frames) / 1000
	return time.Duration(sec * int64(time.Second)).String()
}

// Stop ends playback; it does nothing when idle.
func (s *Session) Stop() { s.stopGen(0) }

// stopGen stops the session if gen is current (0 matches any) and reports
// the kind and position reached.
func (s *Session) stopGen(gen uint64) (Kind, int64, bool) {
	s.opMu.Lock()
	defer s.opMu.Unlock()
	s.mu.Lock()
	if s.stream == nil || (gen != 0 && gen != s.gen) {
		s.mu.Unlock()
		return "", 0, false
	}
	s.gen++
	stream, cancel, done, release, kind := s.stream, s.cancel, s.done, s.release, s.kind
	s.stream, s.cancel, s.done, s.release, s.r, s.ring = nil, nil, nil, nil, nil, nil
	s.mu.Unlock()
	_ = stream.Close()
	cancel()
	<-done
	s.mon.Stop()
	if release != nil {
		release()
	}
	return kind, s.pos.Load(), true
}

// SwitchOutput moves the playing session to another main device without
// stopping it: the position, pause state and buffered audio are kept. When
// the new device fails to open, playback returns to the previous device and
// the error is returned; when that fails too, the session ends as output lost.
// A monitor on the new device is turned off.
func (s *Session) SwitchOutput(mainDev string) error {
	s.opMu.Lock()
	defer s.opMu.Unlock()
	s.mu.Lock()
	if s.stream == nil {
		s.mu.Unlock()
		return i18n.New("side.notPlaying")
	}
	if s.mainDev == mainDev {
		s.mu.Unlock()
		return nil
	}
	oldDev, old, ring := s.mainDev, s.stream, s.ring
	// The new gen is set before Close so a backend that calls onStop while
	// closing cannot end the session.
	s.gen++
	gen := s.gen
	s.mu.Unlock()
	_ = old.Close()
	s.ending.Store(false)

	open := func(dev string) (audio.Stream, error) {
		return s.src.OpenPlayback(dev, Format, s.fill(gen, ring), func() { s.mainStopped(gen) })
	}
	stream, err := open(mainDev)
	if err != nil {
		back, berr := open(oldDev)
		if berr != nil {
			s.mu.Lock()
			s.stream = closedStream{}
			s.mu.Unlock()
			// Asynchronous: it waits for opMu and then ends the session.
			s.mainStopped(gen)
			return err
		}
		s.mu.Lock()
		s.stream = back
		s.mu.Unlock()
		return err
	}
	s.mu.Lock()
	s.stream, s.mainDev = stream, mainDev
	monClash := s.monOn && s.monDev == mainDev
	if monClash {
		s.monOn = false
	}
	s.mu.Unlock()
	if monClash {
		s.mon.Stop()
		s.monitorStopped(i18n.New("side.sameDevice"))
	}
	return nil
}

// closedStream stands in for a stream that failed to reopen until the
// session is stopped.
type closedStream struct{}

func (closedStream) Close() error { return nil }

// Pause holds the output at silence; the position does not advance.
func (s *Session) Pause() error { return s.setPaused(true) }

// Resume continues after Pause.
func (s *Session) Resume() error { return s.setPaused(false) }

func (s *Session) setPaused(p bool) error {
	if !s.Playing() {
		return i18n.New("side.notPlaying")
	}
	s.paused.Store(p)
	return nil
}

// SeekTo moves playback to pos frames.
func (s *Session) SeekTo(pos int64) error {
	s.opMu.Lock()
	defer s.opMu.Unlock()
	s.mu.Lock()
	r, ring, cancel, done := s.r, s.ring, s.cancel, s.done
	s.mu.Unlock()
	if r == nil || ring == nil {
		return i18n.New("side.notPlaying")
	}
	pos = min(max(pos, 0), r.Total())
	s.cbMu.Lock()
	defer s.cbMu.Unlock()
	cancel()
	<-done
	ring.Reset()
	s.eof.Store(false)
	s.ending.Store(false)
	rd := r.Open(pos)
	prefill(ring, rd, &s.eof, &s.readErr)
	ctx, ncancel := context.WithCancel(context.Background())
	ndone := make(chan struct{})
	go s.feed(ctx, ndone, ring, rd)
	s.pos.Store(pos)
	s.mu.Lock()
	s.cancel, s.done = ncancel, ndone
	s.mu.Unlock()
	return nil
}

// SetMonitor turns the monitor on (on device id; empty: system default) or
// off. It is remembered for the next Play. The monitor may not share the
// main device.
func (s *Session) SetMonitor(on bool, deviceID string) error {
	s.opMu.Lock()
	defer s.opMu.Unlock()
	s.mu.Lock()
	playing, mainDev := s.stream != nil, s.mainDev
	s.mu.Unlock()
	if !on {
		s.mu.Lock()
		s.monOn = false
		s.mu.Unlock()
		s.mon.Stop()
		return nil
	}
	if playing && deviceID == mainDev {
		return i18n.New("side.sameDevice")
	}
	s.mu.Lock()
	s.monOn, s.monDev = true, deviceID
	s.mu.Unlock()
	if !playing {
		return nil
	}
	if err := s.startMonitor(deviceID); err != nil {
		s.mu.Lock()
		s.monOn = false
		s.mu.Unlock()
		return err
	}
	return nil
}

// startMonitor (re)opens the monitor device; the main stream is untouched.
func (s *Session) startMonitor(deviceID string) error {
	s.mu.Lock()
	mainDev := s.mainDev
	s.mu.Unlock()
	if deviceID == mainDev {
		return i18n.New("side.sameDevice")
	}
	return s.mon.Restart(deviceID, func() {
		s.mon.Stop()
		s.mu.Lock()
		s.monOn = false
		s.mu.Unlock()
		s.monitorStopped(i18n.New("side.deviceStopped"))
	})
}

func (s *Session) monitorStopped(err error) {
	if s.h.OnMonitorStopped != nil {
		go s.h.OnMonitorStopped(err)
	}
}

func (s *Session) warn(err error) {
	if s.h.OnWarning != nil {
		go s.h.OnWarning(err)
	}
}

// State returns a snapshot; levels cover the audio since the last call.
func (s *Session) State() State {
	s.mu.Lock()
	r, kind, playing, trackID := s.r, s.kind, s.stream != nil, s.trackID
	s.mu.Unlock()
	st := State{Kind: kind, Playing: playing, Paused: playing && s.paused.Load(), Underruns: s.underruns.Load(),
		Monitor: s.mon.Active(), Levels: s.levels(), TrackID: trackID}
	if !playing {
		st.Kind = ""
		return st
	}
	_, st.MonitorUnderruns = s.mon.Stats()
	pos := s.pos.Load()
	st.PosMs = FramesToMs(pos)
	if r != nil {
		st.TotalMs = FramesToMs(r.Total())
		st.Position = r.Locate(pos)
	}
	return st
}
