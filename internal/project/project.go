// Package project implements the on-disk digi2tape project: a directory with
// a digi2tape.json descriptor and the imported tracks as tracks/<id>.wav.
//
// The layout (tracks, cassettes, timing, normalization) is edited in memory
// and written only by Save. New imports wait in the .staging folder until
// Save moves them into tracks/.
package project

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/afrunt/digi2tape/internal/appdata"
	"github.com/afrunt/digi2tape/internal/i18n"
	"github.com/afrunt/digi2tape/internal/loudness"
	"github.com/afrunt/digi2tape/internal/tape"
	"github.com/google/uuid"
)

const (
	// DescriptorName is the project descriptor file name.
	DescriptorName = "digi2tape.json"
	// SchemaVersion is the descriptor version this build reads and writes.
	SchemaVersion = 1
	// TracksDir holds the saved track WAVs.
	TracksDir = "tracks"
	// StagingDir holds imports that Save has not applied yet.
	StagingDir = ".staging"

	maxNameLen  = 200
	maxTextLen  = 200
	maxLabelLen = 100
	maxHistory  = 200
)

// SideKeys are the two cassette sides.
var SideKeys = []string{"A", "B"}

// ValidSide reports whether key is a side name.
func ValidSide(key string) bool { return key == "A" || key == "B" }

// Loudness is the measured loudness of a track WAV.
type Loudness struct {
	LUFS   float64 `json:"lufs"`
	Peak   float64 `json:"peak"`
	Silent bool    `json:"silent"`
}

// FromResult converts a loudness measurement.
func FromResult(r loudness.Result) Loudness {
	l, ok := r.LUFS()
	return Loudness{LUFS: l, Peak: r.Peak, Silent: !ok}
}

// Source records where a track was imported from.
type Source struct {
	Path     string `json:"path"`
	CueTrack int    `json:"cueTrack"`
}

// Track is one imported track. File is relative to the project directory.
type Track struct {
	ID         string   `json:"id"`
	File       string   `json:"file"`
	Title      string   `json:"title"`
	Artist     string   `json:"artist"`
	Album      string   `json:"album"`
	DurationMs int64    `json:"durationMs"`
	Source     Source   `json:"source"`
	Loudness   Loudness `json:"loudness"`
	// Aside marks a track the user took off a side: automatic layout leaves
	// it in Unassigned until it is moved to a side again.
	Aside bool `json:"aside,omitempty"`
	Trim
}

// Trim cuts the start and end of a track and fades its ends. The imported
// WAV is never changed; playback reads only the trimmed range.
type Trim struct {
	TrimStartMs int64 `json:"trimStartMs,omitempty"`
	TrimEndMs   int64 `json:"trimEndMs,omitempty"`
	FadeInMs    int64 `json:"fadeInMs,omitempty"`
	FadeOutMs   int64 `json:"fadeOutMs,omitempty"`
}

// MinPlayMs is the shortest play length a trim may leave.
const MinPlayMs = 1000

// PlayMs is the length of the track on tape after trimming.
func (t Track) PlayMs() int64 { return t.DurationMs - t.TrimStartMs - t.TrimEndMs }

// Trimmed reports whether any trim or fade is set.
func (t Track) Trimmed() bool { return t.Trim != Trim{} }

// Side lists the tracks of one cassette side in play order.
type Side struct {
	TrackIDs   []string   `json:"trackIds"`
	Locked     bool       `json:"locked"`
	RecordedAt *time.Time `json:"recordedAt"`
}

// Sides holds both sides of a cassette.
type Sides struct {
	A Side `json:"A"`
	B Side `json:"B"`
}

// Cassette is one tape in the project.
type Cassette struct {
	ID    string    `json:"id"`
	Label string    `json:"label"`
	Type  tape.Type `json:"type"`
	Sides Sides     `json:"sides"`
}

// Side returns a pointer to the named side, or nil for an unknown key.
func (c *Cassette) Side(key string) *Side {
	switch key {
	case "A":
		return &c.Sides.A
	case "B":
		return &c.Sides.B
	}
	return nil
}

// Normalize holds the project's loudness normalization settings.
type Normalize struct {
	Enabled    bool    `json:"enabled"`
	TargetLUFS float64 `json:"targetLufs"`
}

// Layout is the editable, undoable state of a project.
type Layout struct {
	Timing     tape.Timing `json:"timing"`
	Normalize  Normalize   `json:"normalize"`
	Tracks     []Track     `json:"tracks"`
	Cassettes  []Cassette  `json:"cassettes"`
	Unassigned []string    `json:"unassigned"`
	// BalanceSides makes the automatic layout split each cassette's tracks
	// evenly between sides A and B instead of filling side A first.
	BalanceSides bool `json:"balanceSides,omitempty"`
}

// Track returns the track with id, or nil.
func (l Layout) Track(id string) *Track {
	for i := range l.Tracks {
		if l.Tracks[i].ID == id {
			return &l.Tracks[i]
		}
	}
	return nil
}

// Cassette returns the cassette with id, or nil.
func (l Layout) Cassette(id string) *Cassette {
	for i := range l.Cassettes {
		if l.Cassettes[i].ID == id {
			return &l.Cassettes[i]
		}
	}
	return nil
}

// TrackMs returns the play lengths of ids in order; unknown IDs count as 0.
func (l Layout) TrackMs(ids []string) []int64 {
	idx := make(map[string]int64, len(l.Tracks))
	for _, t := range l.Tracks {
		idx[t.ID] = t.PlayMs()
	}
	out := make([]int64, len(ids))
	for i, id := range ids {
		out[i] = idx[id]
	}
	return out
}

func (l Layout) clone() Layout {
	b, err := json.Marshal(l)
	if err != nil {
		panic(err)
	}
	var c Layout
	if err := json.Unmarshal(b, &c); err != nil {
		panic(err)
	}
	return c
}

type descriptor struct {
	SchemaVersion int       `json:"schemaVersion"`
	Name          string    `json:"name"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
	Layout
}

// DefaultLayout is the layout of a new project.
func DefaultLayout() Layout {
	return Layout{
		Timing:     tape.DefaultTiming(),
		Normalize:  Normalize{Enabled: true, TargetLUFS: loudness.DefaultTarget},
		Tracks:     []Track{},
		Cassettes:  []Cassette{},
		Unassigned: []string{},
	}
}

// Project is an open project. It is safe for concurrent use.
type Project struct {
	mu  sync.Mutex
	dir string
	raw map[string]json.RawMessage // keeps unknown descriptor fields

	name      string
	createdAt time.Time
	updatedAt time.Time

	saved  Layout
	layout Layout
	dirty  bool
	undo   []Layout
	redo   []Layout
	// staged holds IDs whose WAV is in the staging folder, not in tracks/.
	staged  map[string]bool
	missing map[string]bool
	notices []i18n.Key
}

// ValidateName trims and checks a project name.
func ValidateName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if n := utf8.RuneCountInString(name); n < 1 || n > maxNameLen {
		return "", i18n.New("project.nameLength", maxNameLen)
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return "", i18n.New("project.nameChars")
		}
	}
	return name, nil
}

// SanitizeDirName converts a project name into a safe directory name.
func SanitizeDirName(name string) string {
	var b strings.Builder
	for _, r := range name {
		switch {
		case unicode.IsControl(r), strings.ContainsRune(`<>:"/\|?*`, r):
			b.WriteRune('_')
		default:
			b.WriteRune(r)
		}
	}
	s := strings.Trim(strings.TrimSpace(b.String()), ". ")
	if s == "" {
		return "digi2tape-project"
	}
	return s
}

func checkText(label i18n.Key, v string, max int) error {
	if utf8.RuneCountInString(v) > max {
		return i18n.New("project.textLength", label, max)
	}
	for _, r := range v {
		if unicode.IsControl(r) {
			return i18n.New("project.textLength", label, max)
		}
	}
	return nil
}

func checkTarget(dir string) error {
	entries, err := os.ReadDir(dir)
	switch {
	case err == nil:
		if len(entries) > 0 {
			return i18n.New("project.folderNotEmpty", dir)
		}
		return nil
	case errors.Is(err, os.ErrNotExist):
		return nil
	default:
		return err
	}
}

// Create makes dir the folder of a new project. It must be new or empty.
func Create(dir, name string) (*Project, error) {
	name, err := ValidateName(name)
	if err != nil {
		return nil, err
	}
	if err := checkTarget(dir); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(dir, TracksDir), 0o755); err != nil {
		return nil, err
	}
	now := time.Now().UTC().Truncate(time.Second)
	l := DefaultLayout()
	p := &Project{dir: dir, raw: map[string]json.RawMessage{}, name: name, createdAt: now, updatedAt: now,
		saved: l.clone(), layout: l, staged: map[string]bool{}, missing: map[string]bool{}}
	if err := p.writeDescriptor(); err != nil {
		return nil, err
	}
	return p, nil
}

// Open reads and validates the descriptor in dir, repairing an inconsistent
// layout, cleaning interrupted imports and sweeping unreferenced track files.
func Open(dir string) (*Project, error) {
	b, err := os.ReadFile(filepath.Join(dir, DescriptorName))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, i18n.New("project.noDescriptor", DescriptorName)
		}
		return nil, err
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, i18n.New("project.damaged", DescriptorName, err)
	}
	var d descriptor
	if err := json.Unmarshal(b, &d); err != nil {
		return nil, i18n.New("project.damaged", DescriptorName, err)
	}
	if d.SchemaVersion > SchemaVersion {
		return nil, i18n.New("project.newerVersion")
	}
	if d.SchemaVersion < 1 {
		return nil, i18n.New("project.damaged", DescriptorName, errors.New("schemaVersion"))
	}
	if strings.TrimSpace(d.Name) == "" {
		d.Name = filepath.Base(dir)
	}
	p := &Project{dir: dir, raw: raw, name: d.Name, createdAt: d.CreatedAt, updatedAt: d.UpdatedAt,
		staged: map[string]bool{}, missing: map[string]bool{}}
	l := d.Layout
	if repairLayout(&l) {
		p.dirty = true
		p.notices = append(p.notices, "project.repaired")
	}
	p.layout = l
	p.saved = l.clone()
	if ents, err := os.ReadDir(filepath.Join(dir, StagingDir)); err == nil {
		if len(ents) > 0 {
			p.notices = append(p.notices, "project.stagingCleaned")
		}
		_ = os.RemoveAll(filepath.Join(dir, StagingDir))
	}
	p.sweepTracks()
	for _, t := range l.Tracks {
		if _, err := os.Stat(filepath.Join(dir, TracksDir, t.ID+".wav")); err != nil {
			p.missing[t.ID] = true
		}
	}
	return p, nil
}

// repairLayout enforces the invariants of a loaded layout and reports
// whether anything had to change.
func repairLayout(l *Layout) bool {
	changed := false
	norm := l.Timing.Normalize()
	if norm != l.Timing {
		l.Timing, changed = norm, true
	}
	if l.Normalize.TargetLUFS < loudness.MinTarget || l.Normalize.TargetLUFS > loudness.MaxTarget {
		l.Normalize.TargetLUFS, changed = loudness.DefaultTarget, true
	}
	known := map[string]bool{}
	tracks := make([]Track, 0, len(l.Tracks))
	for _, t := range l.Tracks {
		if t.ID == "" || known[t.ID] {
			changed = true
			continue
		}
		known[t.ID] = true
		if want := TracksDir + "/" + t.ID + ".wav"; t.File != want {
			t.File, changed = want, true
		}
		tracks = append(tracks, t)
	}
	l.Tracks = tracks
	placed := map[string]bool{}
	keep := func(ids []string) []string {
		out := make([]string, 0, len(ids))
		for _, id := range ids {
			if !known[id] || placed[id] {
				changed = true
				continue
			}
			placed[id] = true
			out = append(out, id)
		}
		return out
	}
	seenCas := map[string]bool{}
	cas := make([]Cassette, 0, len(l.Cassettes))
	for _, c := range l.Cassettes {
		if c.ID == "" || seenCas[c.ID] {
			c.ID, changed = uuid.NewString(), true
		}
		seenCas[c.ID] = true
		if !c.Type.Valid() {
			c.Type, changed = tape.C90, true
		}
		c.Sides.A.TrackIDs = keep(c.Sides.A.TrackIDs)
		c.Sides.B.TrackIDs = keep(c.Sides.B.TrackIDs)
		cas = append(cas, c)
	}
	l.Cassettes = cas
	l.Unassigned = keep(l.Unassigned)
	for _, t := range l.Tracks {
		if !placed[t.ID] {
			l.Unassigned = append(l.Unassigned, t.ID)
			changed = true
		}
	}
	return changed
}

func (p *Project) sweepTracks() {
	ents, err := os.ReadDir(filepath.Join(p.dir, TracksDir))
	if err != nil {
		return
	}
	ref := map[string]bool{}
	for _, t := range p.saved.Tracks {
		ref[t.ID+".wav"] = true
	}
	for _, e := range ents {
		if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".wav") && !ref[e.Name()] {
			_ = os.Remove(filepath.Join(p.dir, TracksDir, e.Name()))
		}
	}
}

// Dir returns the project directory.
func (p *Project) Dir() string { return p.dir }

// Name returns the project name.
func (p *Project) Name() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.name
}

// Dirty reports whether there are unsaved edits.
func (p *Project) Dirty() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.dirty
}

// TakeNotices returns and clears the one-time messages produced by Open.
func (p *Project) TakeNotices() []i18n.Key {
	p.mu.Lock()
	defer p.mu.Unlock()
	n := p.notices
	p.notices = nil
	return n
}

// Layout returns a copy of the current layout.
func (p *Project) Layout() Layout {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.layout.clone()
}

// NewTrackID returns a fresh track ID and the staging path its WAV must be written to.
func (p *Project) NewTrackID() (string, string, error) {
	id := uuid.NewString()
	dir := filepath.Join(p.dir, StagingDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", "", err
	}
	return id, filepath.Join(dir, id+".wav"), nil
}

// TrackPath returns the absolute path of a track's WAV (staged or saved).
func (p *Project) TrackPath(id string) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.trackPathLocked(id)
}

func (p *Project) trackPathLocked(id string) string {
	if p.staged[id] {
		return filepath.Join(p.dir, StagingDir, id+".wav")
	}
	return filepath.Join(p.dir, TracksDir, id+".wav")
}

// Missing reports whether the track's WAV was missing when the project opened.
func (p *Project) Missing(id string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.missing[id]
}

// Edit applies fn to a copy of the layout as one undo step. When fn returns
// an error the layout is unchanged.
func (p *Project) Edit(fn func(l *Layout) error) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	next := p.layout.clone()
	if err := fn(&next); err != nil {
		return err
	}
	p.undo = append(p.undo, p.layout)
	if len(p.undo) > maxHistory {
		p.undo = p.undo[len(p.undo)-maxHistory:]
	}
	p.redo = nil
	p.layout = next
	p.dirty = true
	return nil
}

// AddTracks appends imported tracks, whose WAVs are already in staging, to
// the pool and to unassigned, then runs place (which may be nil) in the same
// undo step.
func (p *Project) AddTracks(tracks []Track, place func(l *Layout)) error {
	if len(tracks) == 0 {
		return nil
	}
	p.mu.Lock()
	for _, t := range tracks {
		p.staged[t.ID] = true
	}
	p.mu.Unlock()
	return p.Edit(func(l *Layout) error {
		for _, t := range tracks {
			t.File = TracksDir + "/" + t.ID + ".wav"
			l.Tracks = append(l.Tracks, t)
			l.Unassigned = append(l.Unassigned, t.ID)
		}
		if place != nil {
			place(l)
		}
		return nil
	})
}

// CanUndo and CanRedo report whether history is available.
func (p *Project) CanUndo() bool { p.mu.Lock(); defer p.mu.Unlock(); return len(p.undo) > 0 }
func (p *Project) CanRedo() bool { p.mu.Lock(); defer p.mu.Unlock(); return len(p.redo) > 0 }

// Undo restores the previous layout.
func (p *Project) Undo() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.undo) == 0 {
		return i18n.New("project.nothingToUndo")
	}
	p.redo = append(p.redo, p.layout)
	p.layout = p.undo[len(p.undo)-1]
	p.undo = p.undo[:len(p.undo)-1]
	p.dirty = true
	return nil
}

// Redo reapplies the last undone edit.
func (p *Project) Redo() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.redo) == 0 {
		return i18n.New("project.nothingToRedo")
	}
	p.undo = append(p.undo, p.layout)
	p.layout = p.redo[len(p.redo)-1]
	p.redo = p.redo[:len(p.redo)-1]
	p.dirty = true
	return nil
}

// saveHook lets tests simulate a crash between save steps.
var saveHook func(step int) error

// Save applies the edits in three steps: move referenced staged WAVs into
// tracks/, write the descriptor, then delete unreferenced WAVs and staging.
func (p *Project) Save() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := os.MkdirAll(filepath.Join(p.dir, TracksDir), 0o755); err != nil {
		return err
	}
	for _, t := range p.layout.Tracks {
		if !p.staged[t.ID] {
			continue
		}
		if err := os.Rename(filepath.Join(p.dir, StagingDir, t.ID+".wav"), filepath.Join(p.dir, TracksDir, t.ID+".wav")); err != nil {
			return err
		}
		delete(p.staged, t.ID)
	}
	if saveHook != nil {
		if err := saveHook(1); err != nil {
			return err
		}
	}
	prevUpdated := p.updatedAt
	p.updatedAt = time.Now().UTC().Truncate(time.Second)
	p.saved = p.layout.clone()
	if err := p.writeDescriptorLocked(p.dir, p.name); err != nil {
		p.updatedAt = prevUpdated
		return err
	}
	if saveHook != nil {
		if err := saveHook(2); err != nil {
			return err
		}
	}
	p.sweepTracks()
	_ = os.RemoveAll(filepath.Join(p.dir, StagingDir))
	p.staged = map[string]bool{}
	p.undo, p.redo = nil, nil
	p.dirty = false
	return nil
}

// Discard drops every unsaved edit and staged import.
func (p *Project) Discard() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.layout = p.saved.clone()
	_ = os.RemoveAll(filepath.Join(p.dir, StagingDir))
	p.staged = map[string]bool{}
	p.undo, p.redo = nil, nil
	p.dirty = false
}

// Close discards staged imports; the descriptor is left as last saved.
func (p *Project) Close() { p.Discard() }

func (p *Project) writeDescriptor() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.writeDescriptorLocked(p.dir, p.name)
}

func (p *Project) writeDescriptorLocked(dir, name string) error {
	d := descriptor{SchemaVersion: SchemaVersion, Name: name, CreatedAt: p.createdAt, UpdatedAt: p.updatedAt, Layout: p.saved}
	b, err := json.Marshal(d)
	if err != nil {
		return err
	}
	var known map[string]json.RawMessage
	if err := json.Unmarshal(b, &known); err != nil {
		return err
	}
	out := map[string]json.RawMessage{}
	for k, v := range p.raw {
		out[k] = v
	}
	for k, v := range known {
		out[k] = v
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	return appdata.WriteFileAtomic(filepath.Join(dir, DescriptorName), append(data, '\n'), 0o644)
}

// SaveAs writes the current layout, including unsaved edits, as a new
// project in dir and switches this Project to it. The old project keeps its
// last saved state.
func (p *Project) SaveAs(ctx context.Context, dir, name string, progress func(done, total int64)) error {
	name, err := ValidateName(name)
	if err != nil {
		return err
	}
	abs, _ := filepath.Abs(dir)
	cur, _ := filepath.Abs(p.dir)
	if abs == cur {
		return i18n.New("project.sameFolder")
	}
	if err := checkTarget(dir); err != nil {
		return err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	type job struct{ src, dst string }
	var jobs []job
	var total int64
	for _, t := range p.layout.Tracks {
		src := p.trackPathLocked(t.ID)
		st, err := os.Stat(src)
		if err != nil {
			continue
		}
		total += st.Size()
		jobs = append(jobs, job{src, filepath.Join(dir, TracksDir, t.ID+".wav")})
	}
	if err := os.MkdirAll(filepath.Join(dir, TracksDir), 0o755); err != nil {
		return err
	}
	var done int64
	for _, j := range jobs {
		if err := copyFile(ctx, j.src, j.dst, func(n int64) {
			done += n
			if progress != nil {
				progress(done, total)
			}
		}); err != nil {
			_ = os.RemoveAll(dir)
			return err
		}
	}
	oldDir, oldSaved, oldCreated, oldUpdated := p.dir, p.saved, p.createdAt, p.updatedAt
	p.saved = p.layout.clone()
	p.createdAt = time.Now().UTC().Truncate(time.Second)
	p.updatedAt = p.createdAt
	if err := p.writeDescriptorLocked(dir, name); err != nil {
		p.saved, p.createdAt, p.updatedAt = oldSaved, oldCreated, oldUpdated
		_ = os.RemoveAll(dir)
		return err
	}
	_ = os.RemoveAll(filepath.Join(oldDir, StagingDir))
	p.dir, p.name = dir, name
	p.staged = map[string]bool{}
	p.missing = map[string]bool{}
	for _, t := range p.layout.Tracks {
		if _, err := os.Stat(filepath.Join(dir, TracksDir, t.ID+".wav")); err != nil {
			p.missing[t.ID] = true
		}
	}
	p.undo, p.redo = nil, nil
	p.dirty = false
	return nil
}

func copyFile(ctx context.Context, src, dst string, progress func(int64)) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	buf := make([]byte, 1<<20)
	for {
		if err := ctx.Err(); err != nil {
			out.Close()
			return err
		}
		n, rerr := in.Read(buf)
		if n > 0 {
			if _, err := out.Write(buf[:n]); err != nil {
				out.Close()
				return err
			}
			progress(int64(n))
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			out.Close()
			return rerr
		}
	}
	return out.Close()
}
