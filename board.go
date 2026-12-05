package main

import (
	"errors"
	"time"

	"github.com/afrunt/digi2tape/internal/i18n"
	"github.com/afrunt/digi2tape/internal/layout"
	"github.com/afrunt/digi2tape/internal/loudness"
	"github.com/afrunt/digi2tape/internal/project"
	"github.com/afrunt/digi2tape/internal/tape"
)

// TrackView is a track as the board shows it.
type TrackView struct {
	project.Track
	Missing bool    `json:"missing"`
	TooLong bool    `json:"tooLong"`
	GainDB  float64 `json:"gainDb"`
	Capped  bool    `json:"capped"`
	// PlayMs is the length on tape after trimming.
	PlayMs  int64 `json:"playMs"`
	Trimmed bool  `json:"trimmed"`
}

// SideView is one cassette side with its capacity.
type SideView struct {
	project.Side
	UsedMs     int64 `json:"usedMs"`
	CapacityMs int64 `json:"capacityMs"`
	FreeMs     int64 `json:"freeMs"`
	Over       bool  `json:"over"`
	Missing    int   `json:"missing"`
}

// CassetteView is a cassette with both sides.
type CassetteView struct {
	ID    string    `json:"id"`
	Label string    `json:"label"`
	Type  tape.Type `json:"type"`
	A     SideView  `json:"A"`
	B     SideView  `json:"B"`
}

// Suggestion proposes cassettes for the unassigned tracks.
type Suggestion struct {
	Tracks  int       `json:"tracks"`
	Ms      int64     `json:"ms"`
	Count   int       `json:"count"`
	Type    tape.Type `json:"type"`
	OK      bool      `json:"ok"`
	MinType tape.Type `json:"minType"`
}

// ProjectView is everything the board needs.
type ProjectView struct {
	Open    bool        `json:"open"`
	Dir     string      `json:"dir"`
	Name    string      `json:"name"`
	Dirty   bool        `json:"dirty"`
	CanUndo bool        `json:"canUndo"`
	CanRedo bool        `json:"canRedo"`
	Timing  tape.Timing `json:"timing"`
	// BalanceSides is on when the layout splits cassettes evenly between A and B.
	BalanceSides bool                 `json:"balanceSides"`
	Normalize    project.Normalize    `json:"normalize"`
	Tracks       map[string]TrackView `json:"tracks"`
	Cassettes    []CassetteView       `json:"cassettes"`
	Unassigned   []string             `json:"unassigned"`
	TotalMs      int64                `json:"totalMs"`
	Suggestion   *Suggestion          `json:"suggestion"`
	Notices      []string             `json:"notices"`
}

// CurrentProject returns the open project (Open false when none).
func (a *App) CurrentProject() ProjectView {
	a.mu.Lock()
	p := a.proj
	a.mu.Unlock()
	if p == nil {
		return ProjectView{Tracks: map[string]TrackView{}, Cassettes: []CassetteView{}, Unassigned: []string{}, Notices: []string{}}
	}
	return a.view(p)
}

func (a *App) view(p *project.Project) ProjectView {
	l := p.Layout()
	tm := l.Timing.Normalize()
	v := ProjectView{Open: true, Dir: p.Dir(), Name: p.Name(), Dirty: p.Dirty(), CanUndo: p.CanUndo(), CanRedo: p.CanRedo(),
		Timing: tm, BalanceSides: l.BalanceSides, Normalize: l.Normalize, Tracks: map[string]TrackView{}, Cassettes: []CassetteView{},
		Unassigned: append([]string{}, l.Unassigned...), Notices: []string{}}
	tooLong := layout.TooLongIDs(l)
	for _, t := range l.Tracks {
		tv := TrackView{Track: t, Missing: p.Missing(t.ID), TooLong: tooLong[t.ID], PlayMs: t.PlayMs(), Trimmed: t.Trimmed()}
		tv.GainDB, tv.Capped = l.Normalize.GainDB(t.Loudness)
		v.Tracks[t.ID] = tv
		v.TotalMs += t.PlayMs()
	}
	side := func(c project.Cassette, s project.Side) SideView {
		sv := SideView{Side: s, CapacityMs: c.Type.SideMs()}
		if sv.TrackIDs == nil {
			sv.TrackIDs = []string{}
		}
		ms := l.TrackMs(s.TrackIDs)
		sv.UsedMs = tape.SideUsedMs(ms, tm)
		sv.FreeMs = tape.SideFreeMs(c.Type, sv.UsedMs, tm)
		sv.Over = sv.FreeMs < 0
		for _, id := range s.TrackIDs {
			if v.Tracks[id].Missing {
				sv.Missing++
			}
		}
		return sv
	}
	for _, c := range l.Cassettes {
		v.Cassettes = append(v.Cassettes, CassetteView{ID: c.ID, Label: c.Label, Type: c.Type, A: side(c, c.Sides.A), B: side(c, c.Sides.B)})
	}
	if s := a.suggest(l, a.settings.Load().DefaultTape); s.Tracks > 0 {
		v.Suggestion = &s
	}
	for _, k := range p.TakeNotices() {
		v.Notices = append(v.Notices, i18n.T(string(k)))
	}
	return v
}

func (a *App) suggest(l project.Layout, t tape.Type) Suggestion {
	if !t.Valid() {
		t = tape.C90
	}
	s := Suggestion{Type: t}
	tm := l.Timing.Normalize()
	for _, id := range layout.Pending(l) {
		if tr := l.Track(id); tr != nil && !layout.TooLong(tr.PlayMs(), tm) {
			s.Tracks++
			s.Ms += tr.PlayMs()
		}
	}
	s.Count, s.OK, s.MinType = layout.SuggestFor(l, t)
	return s
}

// SuggestCassettes recomputes the suggestion for another cassette type.
func (a *App) SuggestCassettes(t tape.Type) (Suggestion, error) {
	p, err := a.withProject()
	if err != nil {
		return Suggestion{}, err
	}
	return a.suggest(p.Layout(), t), nil
}

// edit applies fn as one undo step and returns the new view. A running
// preview keeps playing unless its track left the project.
func (a *App) edit(fn func(l *project.Layout) error) (ProjectView, error) {
	p, err := a.editable()
	if err != nil {
		return a.CurrentProject(), err
	}
	err = p.Edit(fn)
	if id := a.previewTrackID(); id != "" && p.Layout().Track(id) == nil {
		a.stopPreview()
	}
	return a.CurrentProject(), err
}

// AddCassette appends a cassette of type t.
func (a *App) AddCassette(t tape.Type) (ProjectView, error) {
	return a.edit(func(l *project.Layout) error { _, err := l.AddCassette(t, ""); return err })
}

// AddCassettes appends count cassettes of type t and redistributes, as one step.
func (a *App) AddCassettes(t tape.Type, count int) (ProjectView, error) {
	return a.edit(func(l *project.Layout) error {
		for i := 0; i < max(count, 1); i++ {
			if _, err := l.AddCassette(t, ""); err != nil {
				return err
			}
		}
		layout.Apply(l)
		return nil
	})
}

// RemoveCassette deletes a cassette; its tracks become unassigned.
func (a *App) RemoveCassette(id string) (ProjectView, error) {
	return a.edit(func(l *project.Layout) error { return l.RemoveCassette(id) })
}

// SetCassetteType changes a cassette's length.
func (a *App) SetCassetteType(id string, t tape.Type) (ProjectView, error) {
	return a.edit(func(l *project.Layout) error { return l.SetCassetteType(id, t) })
}

// SetCassetteLabel renames a cassette.
func (a *App) SetCassetteLabel(id, label string) (ProjectView, error) {
	return a.edit(func(l *project.Layout) error { return l.SetCassetteLabel(id, label) })
}

// MoveTrack moves a track to a side position (empty cassetteID: unassigned).
func (a *App) MoveTrack(trackID string, to project.Location) (ProjectView, error) {
	return a.edit(func(l *project.Layout) error { return l.MoveTrack(trackID, to) })
}

// UnassignTrack takes a track off its side and sets it aside in Unassigned.
func (a *App) UnassignTrack(trackID string) (ProjectView, error) {
	return a.edit(func(l *project.Layout) error { return l.UnassignTrack(trackID) })
}

// RemoveTrack deletes a track from the project.
func (a *App) RemoveTrack(trackID string) (ProjectView, error) {
	return a.edit(func(l *project.Layout) error { return l.RemoveTrack(trackID) })
}

// MoveTracks moves several tracks to one location, keeping their board order.
func (a *App) MoveTracks(ids []string, to project.Location) (ProjectView, error) {
	return a.edit(func(l *project.Layout) error { return l.MoveTracks(ids, to) })
}

// UnassignTracks sets aside the listed tracks that are on sides.
func (a *App) UnassignTracks(ids []string) (ProjectView, error) {
	return a.edit(func(l *project.Layout) error { return l.UnassignTracks(ids) })
}

// RemoveTracks deletes several tracks from the project.
func (a *App) RemoveTracks(ids []string) (ProjectView, error) {
	return a.edit(func(l *project.Layout) error { return l.RemoveTracks(ids) })
}

// SortList sorts one side (or Unassigned when cassetteID is empty) by key:
// title, artist, album, duration or source.
func (a *App) SortList(cassetteID, side, key string, desc bool) (ProjectView, error) {
	return a.edit(func(l *project.Layout) error { return layout.SortList(l, cassetteID, side, key, desc) })
}

// FillResult reports a Fill side.
type FillResult struct {
	Project ProjectView `json:"project"`
	Added   int         `json:"added"`
}

var errNothingToFill = errors.New("nothing to fill")

// FillSide appends the pending Unassigned tracks that still fit the side.
// Adding nothing leaves the history untouched.
func (a *App) FillSide(cassetteID, side string) (FillResult, error) {
	var added int
	v, err := a.edit(func(l *project.Layout) error {
		n, err := layout.FillSide(l, cassetteID, side)
		if err == nil && n == 0 {
			return errNothingToFill
		}
		added = n
		return err
	})
	if errors.Is(err, errNothingToFill) {
		err = nil
	}
	return FillResult{Project: v, Added: added}, err
}

// SetTrackMeta edits a track's title and artist.
func (a *App) SetTrackMeta(trackID, title, artist string) (ProjectView, error) {
	return a.edit(func(l *project.Layout) error { return l.SetTrackMeta(trackID, title, artist) })
}

// SetTrackTrim sets a track's trim and fades as one undo step.
func (a *App) SetTrackTrim(trackID string, tr project.Trim) (ProjectView, error) {
	return a.edit(func(l *project.Layout) error { return l.SetTrackTrim(trackID, tr) })
}

// SetSideLocked locks or unlocks a side against redistribution.
func (a *App) SetSideLocked(cassetteID, side string, locked bool) (ProjectView, error) {
	return a.edit(func(l *project.Layout) error { return l.SetSideLocked(cassetteID, side, locked) })
}

// MarkSideRecorded sets or clears the "side recorded" mark.
func (a *App) MarkSideRecorded(cassetteID, side string, recorded bool) (ProjectView, error) {
	p, err := a.withProject()
	if err != nil {
		return a.CurrentProject(), err
	}
	if a.jobRunning() {
		return a.CurrentProject(), i18n.New("app.waitForTheCurrentOperation")
	}
	var at time.Time
	if recorded {
		at = time.Now().UTC().Truncate(time.Second)
	}
	err = p.Edit(func(l *project.Layout) error { return l.MarkRecorded(cassetteID, side, at) })
	return a.CurrentProject(), err
}

// SetTiming changes the lead-in, gap, tail margin and A/B balancing and
// redistributes, as one step.
func (a *App) SetTiming(t tape.Timing, balanceSides bool) (ProjectView, error) {
	return a.edit(func(l *project.Layout) error {
		l.SetTiming(t)
		l.SetBalanceSides(balanceSides)
		layout.Apply(l)
		return nil
	})
}

// Redistribute refills the unlocked sides in order.
func (a *App) Redistribute() (ProjectView, error) {
	return a.edit(func(l *project.Layout) error { layout.Apply(l); return nil })
}

// SetNormalize switches loudness normalization and sets its target in LUFS.
func (a *App) SetNormalize(enabled bool, target float64) (ProjectView, error) {
	return a.edit(func(l *project.Layout) error { return l.SetNormalize(enabled, target) })
}

// NormalizeLimits describes the target range.
type NormalizeLimits struct {
	Min         float64 `json:"min"`
	Max         float64 `json:"max"`
	Default     float64 `json:"default"`
	PeakCeiling float64 `json:"peakCeiling"`
}

// GetNormalizeLimits returns the target range for the dialog.
func (a *App) GetNormalizeLimits() NormalizeLimits {
	return NormalizeLimits{Min: loudness.MinTarget, Max: loudness.MaxTarget, Default: loudness.DefaultTarget, PeakCeiling: loudness.PeakCeiling}
}
