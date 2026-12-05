package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/afrunt/digi2tape/internal/convert"
	"github.com/afrunt/digi2tape/internal/i18n"
	"github.com/afrunt/digi2tape/internal/layout"
	"github.com/afrunt/digi2tape/internal/project"
	"github.com/afrunt/digi2tape/internal/scan"
)

// ScanSources lists the importable tracks in files and folders.
func (a *App) ScanSources(paths []string) ([]scan.Candidate, error) {
	p, err := a.withProject()
	if err != nil {
		return nil, err
	}
	cs, err := scan.Scan(context.Background(), paths)
	if err != nil {
		return nil, err
	}
	if len(cs) == 0 {
		return nil, i18n.New("import.nothing")
	}
	markInProject(cs, p.Layout())
	return cs, nil
}

// markInProject flags candidates whose source the project already holds.
func markInProject(cs []scan.Candidate, l project.Layout) {
	type key struct {
		path string
		cue  int
	}
	have := map[key]bool{}
	for _, t := range l.Tracks {
		if t.Source.Path != "" {
			have[key{cleanAbs(t.Source.Path), t.Source.CueTrack}] = true
		}
	}
	for i := range cs {
		if cs[i].Error == "" && have[key{cleanAbs(cs[i].Path), cs[i].CueTrack}] {
			cs[i].InProject = true
		}
	}
}

func cleanAbs(p string) string {
	if a, err := filepath.Abs(p); err == nil {
		return a
	}
	return filepath.Clean(p)
}

// ImportResult reports an import.
type ImportResult struct {
	Project  ProjectView `json:"project"`
	Imported int         `json:"imported"`
	// Messages holds one line per failed track and the cancel notice.
	Messages []string `json:"messages"`
}

// ImportCandidates converts the chosen candidates into the project in the
// background (progress events, CancelJob stops it). The converted tracks
// are added to the unassigned list and the board is redistributed, as one
// undo step. A cancelled import keeps the tracks already converted.
//
// When target names a side, the tracks are appended to that side instead
// (it may overflow) and the board is not redistributed; a locked or missing
// side falls back to the normal placement.
func (a *App) ImportCandidates(cands []scan.Candidate, target *project.Location) (ImportResult, error) {
	p, err := a.ready()
	if err != nil {
		return ImportResult{Project: a.CurrentProject()}, err
	}
	ctx, done, err := a.beginJob()
	if err != nil {
		return ImportResult{Project: a.CurrentProject()}, err
	}
	tracks, msgs := a.convertAll(ctx, p, cands)
	done()
	res := ImportResult{Imported: len(tracks), Messages: msgs}
	if len(tracks) > 0 {
		if err := p.AddTracks(tracks, func(l *project.Layout) { placeImported(l, tracks, target) }); err != nil {
			res.Project = a.CurrentProject()
			return res, err
		}
	}
	res.Project = a.CurrentProject()
	if res.Messages == nil {
		res.Messages = []string{}
	}
	return res, nil
}

func (a *App) convertAll(ctx context.Context, p *project.Project, cands []scan.Candidate) ([]project.Track, []string) {
	var total, base int64
	for _, c := range cands {
		total += max(c.DurationMs, 1)
	}
	var tracks []project.Track
	var msgs []string
	for _, c := range cands {
		if ctx.Err() != nil {
			msgs = append(msgs, i18n.T("import.cancelled", len(tracks), len(cands)))
			break
		}
		weight := max(c.DurationMs, 1)
		a.emit("progress", Progress{Kind: "import", Done: base, Total: total, Label: c.Title})
		t, err := a.convertOne(ctx, p, c, func(d, n int64) {
			if n > 0 {
				a.emit("progress", Progress{Kind: "import", Done: base + weight*min(d, n)/n, Total: total, Label: c.Title})
			}
		})
		base += weight
		if err != nil {
			if errors.Is(err, context.Canceled) {
				msgs = append(msgs, i18n.T("import.cancelled", len(tracks), len(cands)))
				break
			}
			msgs = append(msgs, i18n.T("import.failed", c.Title, err))
			continue
		}
		tracks = append(tracks, t)
	}
	return tracks, msgs
}

func (a *App) convertOne(ctx context.Context, p *project.Project, c scan.Candidate, progress func(d, n int64)) (project.Track, error) {
	if c.Error != "" {
		return project.Track{}, errors.New(c.Error)
	}
	id, path, err := p.NewTrackID()
	if err != nil {
		return project.Track{}, err
	}
	res, err := convert.Convert(ctx, c.Path, path, c.Range, progress)
	if err != nil {
		_ = os.Remove(path)
		return project.Track{}, err
	}
	return project.Track{ID: id, Title: c.Title, Artist: c.Artist, Album: c.Album, DurationMs: res.DurationMs,
		Source:   project.Source{Path: c.Path, CueTrack: c.CueTrack},
		Loudness: project.FromResult(res.Loudness)}, nil
}

// placeImported puts freshly added tracks onto the target side, or reflows
// the board when there is no usable target.
func placeImported(l *project.Layout, tracks []project.Track, target *project.Location) {
	if target != nil && target.CassetteID != "" {
		if c := l.Cassette(target.CassetteID); c != nil {
			if s := c.Side(target.Side); s != nil && !s.Locked {
				for _, t := range tracks {
					if err := l.MoveTrack(t.ID, project.Location{CassetteID: target.CassetteID, Side: target.Side, Index: -1}); err != nil {
						layout.Apply(l)
						return
					}
				}
				return
			}
		}
	}
	layout.Apply(l)
}
