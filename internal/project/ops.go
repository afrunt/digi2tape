package project

import (
	"slices"
	"strings"
	"time"

	"github.com/afrunt/digi2tape/internal/i18n"
	"github.com/afrunt/digi2tape/internal/loudness"
	"github.com/afrunt/digi2tape/internal/tape"
	"github.com/google/uuid"
)

// Location is where a track sits: a cassette side, or unassigned when
// CassetteID is empty.
type Location struct {
	CassetteID string `json:"cassetteId"`
	Side       string `json:"side"`
	Index      int    `json:"index"`
}

// Find returns the location of a track and whether it was found.
func (l Layout) Find(trackID string) (Location, bool) {
	if i := slices.Index(l.Unassigned, trackID); i >= 0 {
		return Location{Index: i}, true
	}
	for _, c := range l.Cassettes {
		for _, k := range SideKeys {
			if i := slices.Index(c.Side(k).TrackIDs, trackID); i >= 0 {
				return Location{CassetteID: c.ID, Side: k, Index: i}, true
			}
		}
	}
	return Location{}, false
}

// list returns the track list at loc (ignoring Index) and its side for lock checks.
func (l *Layout) list(cassetteID, side string) (*[]string, *Side, error) {
	if cassetteID == "" {
		return &l.Unassigned, nil, nil
	}
	c := l.Cassette(cassetteID)
	if c == nil {
		return nil, nil, i18n.New("project.unknownCassette")
	}
	s := c.Side(side)
	if s == nil {
		return nil, nil, i18n.New("project.unknownSide", side)
	}
	return &s.TrackIDs, s, nil
}

// AddCassette appends a cassette and returns its ID.
func (l *Layout) AddCassette(t tape.Type, label string) (string, error) {
	if !t.Valid() {
		return "", i18n.New("project.badTapeType", string(t))
	}
	label = strings.TrimSpace(label)
	if err := checkText("project.label.cassette", label, maxLabelLen); err != nil {
		return "", err
	}
	id := uuid.NewString()
	l.Cassettes = append(l.Cassettes, Cassette{ID: id, Label: label, Type: t,
		Sides: Sides{A: Side{TrackIDs: []string{}}, B: Side{TrackIDs: []string{}}}})
	return id, nil
}

// RemoveCassette deletes a cassette; its tracks go to the end of unassigned.
func (l *Layout) RemoveCassette(id string) error {
	i := slices.IndexFunc(l.Cassettes, func(c Cassette) bool { return c.ID == id })
	if i < 0 {
		return i18n.New("project.unknownCassette")
	}
	c := l.Cassettes[i]
	l.Unassigned = append(l.Unassigned, c.Sides.A.TrackIDs...)
	l.Unassigned = append(l.Unassigned, c.Sides.B.TrackIDs...)
	l.Cassettes = slices.Delete(l.Cassettes, i, i+1)
	return nil
}

// SetCassetteType changes a cassette's length.
func (l *Layout) SetCassetteType(id string, t tape.Type) error {
	c := l.Cassette(id)
	if c == nil {
		return i18n.New("project.unknownCassette")
	}
	if !t.Valid() {
		return i18n.New("project.badTapeType", string(t))
	}
	c.Type = t
	return nil
}

// SetCassetteLabel renames a cassette.
func (l *Layout) SetCassetteLabel(id, label string) error {
	c := l.Cassette(id)
	if c == nil {
		return i18n.New("project.unknownCassette")
	}
	label = strings.TrimSpace(label)
	if err := checkText("project.label.cassette", label, maxLabelLen); err != nil {
		return err
	}
	c.Label = label
	return nil
}

// MoveTrack moves a track to index in the target list (cassetteID "" means
// unassigned). An index outside the list appends. Locked sides refuse moves.
// Moving from a side to Unassigned sets the track aside; moving to a side
// clears that mark; moving within Unassigned keeps it.
func (l *Layout) MoveTrack(trackID string, to Location) error {
	from, ok := l.Find(trackID)
	if !ok {
		return i18n.New("project.unknownTrack")
	}
	src, srcSide, err := l.list(from.CassetteID, from.Side)
	if err != nil {
		return err
	}
	dst, dstSide, err := l.list(to.CassetteID, to.Side)
	if err != nil {
		return err
	}
	if srcSide != nil && srcSide.Locked {
		return i18n.New("project.sideLocked", from.Side)
	}
	if dstSide != nil && dstSide.Locked {
		return i18n.New("project.sideLocked", to.Side)
	}
	*src = slices.Delete(*src, from.Index, from.Index+1)
	idx := to.Index
	if idx < 0 || idx > len(*dst) {
		idx = len(*dst)
	}
	*dst = slices.Insert(*dst, idx, trackID)
	if t := l.Track(trackID); t != nil {
		switch {
		case to.CassetteID != "":
			t.Aside = false
		case from.CassetteID != "":
			t.Aside = true
		}
	}
	return nil
}

// UnassignTrack takes a track off its side and sets it aside at the end of
// Unassigned.
func (l *Layout) UnassignTrack(trackID string) error {
	from, ok := l.Find(trackID)
	if !ok {
		return i18n.New("project.unknownTrack")
	}
	if from.CassetteID == "" {
		return i18n.New("project.notOnSide")
	}
	return l.MoveTrack(trackID, Location{Index: -1})
}

// RemoveTrack deletes a track from the project.
func (l *Layout) RemoveTrack(trackID string) error {
	from, ok := l.Find(trackID)
	if !ok {
		return i18n.New("project.unknownTrack")
	}
	list, side, err := l.list(from.CassetteID, from.Side)
	if err != nil {
		return err
	}
	if side != nil && side.Locked {
		return i18n.New("project.sideLocked", from.Side)
	}
	*list = slices.Delete(*list, from.Index, from.Index+1)
	l.Tracks = slices.DeleteFunc(l.Tracks, func(t Track) bool { return t.ID == trackID })
	return nil
}

// SetTrackMeta edits a track's title and artist.
func (l *Layout) SetTrackMeta(trackID, title, artist string) error {
	t := l.Track(trackID)
	if t == nil {
		return i18n.New("project.unknownTrack")
	}
	title, artist = strings.TrimSpace(title), strings.TrimSpace(artist)
	if err := checkText("project.label.title", title, maxTextLen); err != nil {
		return err
	}
	if err := checkText("project.label.artist", artist, maxTextLen); err != nil {
		return err
	}
	t.Title, t.Artist = title, artist
	return nil
}

// SetSideLocked locks or unlocks a side. Locked sides keep their tracks
// during automatic distribution and refuse moves.
func (l *Layout) SetSideLocked(cassetteID, side string, locked bool) error {
	_, s, err := l.list(cassetteID, side)
	if err != nil {
		return err
	}
	if s == nil {
		return i18n.New("project.unknownCassette")
	}
	s.Locked = locked
	return nil
}

// MarkRecorded stores when a side was recorded to tape; a zero time clears it.
func (l *Layout) MarkRecorded(cassetteID, side string, at time.Time) error {
	_, s, err := l.list(cassetteID, side)
	if err != nil {
		return err
	}
	if s == nil {
		return i18n.New("project.unknownCassette")
	}
	if at.IsZero() {
		s.RecordedAt = nil
		return nil
	}
	at = at.UTC().Truncate(time.Second)
	s.RecordedAt = &at
	return nil
}

// SetTiming changes lead-in, gap and tail margin (clamped to valid ranges).
func (l *Layout) SetTiming(t tape.Timing) { l.Timing = t.Normalize() }

// SetBalanceSides switches A/B balancing of the automatic layout.
func (l *Layout) SetBalanceSides(on bool) { l.BalanceSides = on }

// SetNormalize changes the loudness normalization settings.
func (l *Layout) SetNormalize(enabled bool, target float64) error {
	if target < loudness.MinTarget || target > loudness.MaxTarget {
		return i18n.New("project.badTarget", int(loudness.MinTarget), int(loudness.MaxTarget))
	}
	l.Normalize = Normalize{Enabled: enabled, TargetLUFS: target}
	return nil
}
