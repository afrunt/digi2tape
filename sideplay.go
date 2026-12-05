package main

import (
	"slices"

	"github.com/afrunt/digi2tape/internal/audio"
	"github.com/afrunt/digi2tape/internal/i18n"
	"github.com/afrunt/digi2tape/internal/project"
	"github.com/afrunt/digi2tape/internal/settings"
	"github.com/afrunt/digi2tape/internal/sideplayer"
	"github.com/afrunt/digi2tape/internal/tape"
)

// PlaybackDevices lists the output devices.
func (a *App) PlaybackDevices() ([]audio.Device, error) {
	ds, err := a.src.PlaybackDevices()
	if ds == nil {
		ds = []audio.Device{}
	}
	return ds, err
}

// resolveDevice turns a remembered device name into its current ID. An empty
// or vanished name falls back to the system default output.
func (a *App) resolveDevice(name string) (string, error) {
	ds, err := a.src.PlaybackDevices()
	if err != nil {
		return "", err
	}
	if len(ds) == 0 {
		return "", i18n.New("side.noOutput")
	}
	def := ds[0].ID
	for _, d := range ds {
		if name != "" && d.Name == name {
			return d.ID, nil
		}
		if d.IsDefault {
			def = d.ID
		}
	}
	return def, nil
}

// SetOutputDevice chooses the output that feeds the deck (empty: default).
func (a *App) SetOutputDevice(name string) error {
	if a.player.Playing() {
		return i18n.New("app.stopPlaybackFirst")
	}
	return a.updateSettings(func(s *settings.Settings) { s.OutputDeviceName = name })
}

// SetPreviewDevice chooses the output for track previews (empty: default). A
// running preview moves to the new output and keeps playing; when that fails
// the setting is not changed. Side playback is not affected.
func (a *App) SetPreviewDevice(name string) error {
	if a.player.Playing() && a.player.State().Kind == sideplayer.KindPreview {
		dev, err := a.resolveDevice(name)
		if err != nil {
			return err
		}
		if err := a.player.SwitchOutput(dev); err != nil {
			return err
		}
	}
	return a.updateSettings(func(s *settings.Settings) { s.PreviewDeviceName = name })
}

// SetMonitorDevice chooses the monitor output (empty: default). A running
// monitor moves to the new device.
func (a *App) SetMonitorDevice(name string) error {
	if err := a.updateSettings(func(s *settings.Settings) { s.MonitorDeviceName = name }); err != nil {
		return err
	}
	if a.player.State().Monitor {
		return a.SetMonitor(true)
	}
	return nil
}

// SetMonitor switches listening on the monitor output on or off.
func (a *App) SetMonitor(on bool) error {
	if !on {
		return a.player.SetMonitor(false, "")
	}
	cfg := a.settings.Load()
	id, err := a.resolveDevice(cfg.MonitorDeviceName)
	if err != nil {
		return err
	}
	main, err := a.resolveDevice(cfg.OutputDeviceName)
	if err != nil {
		return err
	}
	if id == main {
		return i18n.New("side.sameDevice")
	}
	return a.player.SetMonitor(true, id)
}

// sideItems checks that a side can be played and lists its tracks.
// trimDB (the deck output trim) is added to every track's gain.
func (a *App) sideItems(p *project.Project, cassetteID, side string, trimDB float64) ([]sideplayer.Item, tape.Timing, error) {
	l := p.Layout()
	tm := l.Timing.Normalize()
	c := l.Cassette(cassetteID)
	if c == nil {
		return nil, tm, i18n.New("project.unknownCassette")
	}
	s := c.Side(side)
	if s == nil {
		return nil, tm, i18n.New("project.unknownCassette")
	}
	if len(s.TrackIDs) == 0 {
		return nil, tm, i18n.New("side.empty")
	}
	if !tape.Fits(c.Type, l.TrackMs(s.TrackIDs), tm) {
		return nil, tm, i18n.New("side.over")
	}
	missing := 0
	items := make([]sideplayer.Item, 0, len(s.TrackIDs))
	for _, id := range s.TrackIDs {
		t := l.Track(id)
		if t == nil || p.Missing(id) {
			missing++
			continue
		}
		g, _ := l.Normalize.GainDB(t.Loudness)
		items = append(items, trackItem(p, *t, g+trimDB))
	}
	if missing > 0 {
		return nil, tm, i18n.New("side.missing", missing)
	}
	return items, tm, nil
}

// PlaySide plays a cassette side to the deck output from fromMs, with the
// lead-in silence and gaps between tracks.
func (a *App) PlaySide(cassetteID, side string, fromMs int64) (SideState, error) {
	p, err := a.withProject()
	if err != nil {
		return a.SideState(), err
	}
	if a.jobRunning() {
		return a.SideState(), i18n.New("app.waitForTheCurrentOperation")
	}
	if a.sidePlaying() {
		return a.SideState(), i18n.New("side.busy")
	}
	items, tm, err := a.sideItems(p, cassetteID, side, a.settings.Load().OutputTrimDB)
	if err != nil {
		return a.SideState(), err
	}
	r, err := sideplayer.NewRenderer(items, tm.LeadInMs, tm.GapMs)
	if err != nil {
		return a.SideState(), err
	}
	dev, err := a.resolveDevice(a.settings.Load().OutputDeviceName)
	if err != nil {
		return a.SideState(), err
	}
	a.stopPreview()
	a.player.Stop()
	a.mu.Lock()
	a.playing = sideRef{CassetteID: cassetteID, Side: side}
	a.mu.Unlock()
	if err := a.player.Play(sideplayer.KindSide, r, sideplayer.MsToFrames(max(fromMs, 0)), dev); err != nil {
		a.mu.Lock()
		a.playing = sideRef{}
		a.mu.Unlock()
		return a.SideState(), err
	}
	return a.SideState(), nil
}

// trackItem is the render item of a track with its trim and fades.
func trackItem(p *project.Project, t project.Track, gainDB float64) sideplayer.Item {
	return sideplayer.Item{ID: t.ID, Path: p.TrackPath(t.ID), GainDB: gainDB,
		TrimStartMs: t.TrimStartMs, TrimEndMs: t.TrimEndMs, FadeInMs: t.FadeInMs, FadeOutMs: t.FadeOutMs}
}

// PreviewTrack plays one track (with its normalization gain) on the preview
// output from fromMs into its play range. A non-nil trim is used instead of
// the saved one, so the trim dialog can be heard before it is applied. It is
// refused while a side plays.
func (a *App) PreviewTrack(trackID string, fromMs int64, trim *project.Trim) (SideState, error) {
	p, err := a.withProject()
	if err != nil {
		return a.SideState(), err
	}
	if a.sidePlaying() {
		return a.SideState(), i18n.New("side.busy")
	}
	l := p.Layout()
	t := l.Track(trackID)
	if t == nil {
		return a.SideState(), i18n.New("project.unknownTrack")
	}
	if p.Missing(trackID) {
		return a.SideState(), i18n.New("side.missing", 1)
	}
	tr := *t
	if trim != nil {
		if err := trim.Validate(t.DurationMs); err != nil {
			return a.SideState(), err
		}
		tr.Trim = *trim
	}
	g, _ := l.Normalize.GainDB(t.Loudness)
	r, err := sideplayer.NewRenderer([]sideplayer.Item{trackItem(p, tr, g)}, 0, 0)
	if err != nil {
		return a.SideState(), err
	}
	pos := min(sideplayer.MsToFrames(max(fromMs, 0)), max(r.Total()-1, 0))
	dev, err := a.resolveDevice(a.settings.Load().PreviewDeviceName)
	if err != nil {
		return a.SideState(), err
	}
	a.player.Stop()
	if err := a.player.Play(sideplayer.KindPreview, r, pos, dev); err != nil {
		return a.SideState(), err
	}
	a.player.SetTrackID(trackID)
	return a.SideState(), nil
}

// PlayTone plays a calibration tone (400/1000/10000 Hz at -20/-10/0 dBFS,
// plus the output trim) on the deck output until stopped.
func (a *App) PlayTone(hz, dbfs int) (SideState, error) {
	if !slices.Contains(settings.ToneFreqs, hz) || !slices.Contains(settings.ToneLevels, dbfs) {
		return a.SideState(), i18n.New("side.badTone")
	}
	if a.sidePlaying() {
		return a.SideState(), i18n.New("side.busy")
	}
	st := a.settings.Load()
	dev, err := a.resolveDevice(st.OutputDeviceName)
	if err != nil {
		return a.SideState(), err
	}
	a.stopPreview()
	a.player.Stop()
	err = a.player.PlayTone(dev, float64(hz), float64(dbfs)+st.OutputTrimDB)
	return a.SideState(), err
}

// PauseSide pauses playback.
func (a *App) PauseSide() error { return a.player.Pause() }

// ResumeSide resumes playback.
func (a *App) ResumeSide() error { return a.player.Resume() }

// StopSide stops playback.
func (a *App) StopSide() { a.player.Stop() }

// SeekSide moves playback to ms from the start of the side.
func (a *App) SeekSide(ms int64) error { return a.player.SeekTo(sideplayer.MsToFrames(max(ms, 0))) }

// SideState is the playback state with the side being played. Its fields are
// spelled out instead of embedding sideplayer.State so the Wails binding
// generator emits the nested Position and ChannelLevel types.
type SideState struct {
	Kind             sideplayer.Kind      `json:"kind"`
	Playing          bool                 `json:"playing"`
	Paused           bool                 `json:"paused"`
	PosMs            int64                `json:"posMs"`
	TotalMs          int64                `json:"totalMs"`
	Position         sideplayer.Position  `json:"position"`
	Levels           []audio.ChannelLevel `json:"levels"`
	Underruns        uint64               `json:"underruns"`
	Monitor          bool                 `json:"monitor"`
	TrackID          string               `json:"trackId"`
	MonitorUnderruns uint64               `json:"monitorUnderruns"`
	CassetteID       string               `json:"cassetteId"`
	Side             string               `json:"side"`
}

// SideState returns the current playback state; the UI polls it.
func (a *App) SideState() SideState {
	s := a.player.State()
	st := SideState{Kind: s.Kind, Playing: s.Playing, Paused: s.Paused, PosMs: s.PosMs, TotalMs: s.TotalMs,
		Position: s.Position, Levels: s.Levels, Underruns: s.Underruns, Monitor: s.Monitor,
		TrackID: s.TrackID, MonitorUnderruns: s.MonitorUnderruns}
	if st.Levels == nil {
		st.Levels = []audio.ChannelLevel{}
	}
	if st.Kind == sideplayer.KindSide && st.Playing {
		a.mu.Lock()
		st.CassetteID, st.Side = a.playing.CassetteID, a.playing.Side
		a.mu.Unlock()
	}
	return st
}

// SideEnd reports the end of playback to the UI.
type SideEnd struct {
	Kind       sideplayer.Kind `json:"kind"`
	CassetteID string          `json:"cassetteId"`
	Side       string          `json:"side"`
	Finished   bool            `json:"finished"`
	PosMs      int64           `json:"posMs"`
	Error      string          `json:"error"`
}

// previewTrackID returns the track a running (or paused) preview plays, or "".
func (a *App) previewTrackID() string {
	if a.player == nil || !a.player.Playing() {
		return ""
	}
	st := a.player.State()
	if st.Kind != sideplayer.KindPreview {
		return ""
	}
	return st.TrackID
}

// stopPreview stops a running preview and tells the UI, which would otherwise
// keep showing it as playing (Session.Stop reports no end).
func (a *App) stopPreview() {
	if a.player == nil || !a.player.Playing() || a.player.State().Kind != sideplayer.KindPreview {
		return
	}
	a.player.Stop()
	a.emit("side-end", SideEnd{Kind: sideplayer.KindPreview})
}

func (a *App) playbackEnded(kind sideplayer.Kind, finished bool, pos int64, err error) {
	ev := SideEnd{Kind: kind, Finished: finished, PosMs: sideplayer.FramesToMs(pos)}
	if kind == sideplayer.KindSide {
		a.mu.Lock()
		ev.CassetteID, ev.Side = a.playing.CassetteID, a.playing.Side
		a.playing = sideRef{}
		a.mu.Unlock()
	}
	if err != nil {
		ev.Error = err.Error()
	}
	a.emit("side-end", ev)
}
