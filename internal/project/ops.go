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

// List returns the track list at a location (cassetteID "" is Unassigned)
// and its side, nil for Unassigned.
func (l *Layout) List(cassetteID, side string) (*[]string, *Side, error) {
	return l.list(cassetteID, side)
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

// boardOrder returns the locations of ids in board order (Unassigned first,
// then cassettes in order, A before B), failing on an unknown or repeated id.
func (l *Layout) boardOrder(ids []string) ([]string, map[string]Location, error) {
	want := map[string]bool{}
	for _, id := range ids {
		want[id] = true
	}
	locs := map[string]Location{}
	var out []string
	visit := func(cassetteID, side string, list []string) {
		for i, id := range list {
			if want[id] {
				if _, dup := locs[id]; !dup {
					out = append(out, id)
				}
				locs[id] = Location{CassetteID: cassetteID, Side: side, Index: i}
			}
		}
	}
	visit("", "", l.Unassigned)
	for _, c := range l.Cassettes {
		for _, k := range SideKeys {
			visit(c.ID, k, c.Side(k).TrackIDs)
		}
	}
	if len(out) != len(want) {
		return nil, nil, i18n.New("project.unknownTrack")
	}
	return out, locs, nil
}

// MoveTracks moves several tracks to one location, keeping their board
// order. to.Index is a position in the target list after the moved tracks
// are taken out of it; -1 or out of range appends. Aside rules follow
// MoveTrack; any locked source or target side refuses the whole move.
func (l *Layout) MoveTracks(ids []string, to Location) error {
	order, locs, err := l.boardOrder(ids)
	if err != nil {
		return err
	}
	if len(order) == 0 {
		return nil
	}
	dst, dstSide, err := l.list(to.CassetteID, to.Side)
	if err != nil {
		return err
	}
	if dstSide != nil && dstSide.Locked {
		return i18n.New("project.sideLocked", to.Side)
	}
	moving := map[string]bool{}
	for _, id := range order {
		from := locs[id]
		_, side, err := l.list(from.CassetteID, from.Side)
		if err != nil {
			return err
		}
		if side != nil && side.Locked {
			return i18n.New("project.sideLocked", from.Side)
		}
		moving[id] = true
	}
	drop := func(list *[]string) { *list = slices.DeleteFunc(*list, func(id string) bool { return moving[id] }) }
	drop(&l.Unassigned)
	for i := range l.Cassettes {
		for _, k := range SideKeys {
			drop(&l.Cassettes[i].Side(k).TrackIDs)
		}
	}
	idx := to.Index
	if idx < 0 || idx > len(*dst) {
		idx = len(*dst)
	}
	*dst = slices.Insert(*dst, idx, order...)
	for _, id := range order {
		if t := l.Track(id); t != nil {
			switch {
			case to.CassetteID != "":
				t.Aside = false
			case locs[id].CassetteID != "":
				t.Aside = true
			}
		}
	}
	return nil
}

// UnassignTracks sets aside every listed track that is on a side; tracks
// already in Unassigned stay where they are.
func (l *Layout) UnassignTracks(ids []string) error {
	order, locs, err := l.boardOrder(ids)
	if err != nil {
		return err
	}
	var onSide []string
	for _, id := range order {
		if locs[id].CassetteID != "" {
			onSide = append(onSide, id)
		}
	}
	if len(onSide) == 0 {
		return i18n.New("project.notOnSide")
	}
	return l.MoveTracks(onSide, Location{Index: -1})
}

// RemoveTracks deletes several tracks; a locked side refuses the whole removal.
func (l *Layout) RemoveTracks(ids []string) error {
	order, locs, err := l.boardOrder(ids)
	if err != nil {
		return err
	}
	for _, id := range order {
		if from := locs[id]; from.CassetteID != "" {
			if _, side, _ := l.list(from.CassetteID, from.Side); side != nil && side.Locked {
				return i18n.New("project.sideLocked", from.Side)
			}
		}
	}
	for _, id := range order {
		if err := l.RemoveTrack(id); err != nil {
			return err
		}
	}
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

// SetTrackTrim sets a track's trim and fades. It is refused on a locked side,
// because it changes the side's length.
func (l *Layout) SetTrackTrim(trackID string, tr Trim) error {
	t := l.Track(trackID)
	if t == nil {
		return i18n.New("project.unknownTrack")
	}
	if loc, ok := l.Find(trackID); ok && loc.CassetteID != "" {
		if _, s, err := l.list(loc.CassetteID, loc.Side); err == nil && s.Locked {
			return i18n.New("project.sideLocked", loc.Side)
		}
	}
	if err := tr.Validate(t.DurationMs); err != nil {
		return err
	}
	t.Trim = tr
	return nil
}

// Validate checks a trim for a track of durationMs: no negative values, at
// least MinPlayMs left to play, and fades within the play length.
func (tr Trim) Validate(durationMs int64) error {
	if tr.TrimStartMs < 0 || tr.TrimEndMs < 0 || tr.FadeInMs < 0 || tr.FadeOutMs < 0 {
		return i18n.New("project.trimNegative")
	}
	play := durationMs - tr.TrimStartMs - tr.TrimEndMs
	if play < MinPlayMs {
		return i18n.New("project.trimTooShort", MinPlayMs/1000)
	}
	if tr.FadeInMs+tr.FadeOutMs > play {
		return i18n.New("project.fadeTooLong")
	}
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
