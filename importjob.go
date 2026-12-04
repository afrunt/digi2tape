package main

import (
	"context"
	"errors"
	"os"

	"github.com/afrunt/digi2tape/internal/convert"
	"github.com/afrunt/digi2tape/internal/i18n"
	"github.com/afrunt/digi2tape/internal/layout"
	"github.com/afrunt/digi2tape/internal/project"
	"github.com/afrunt/digi2tape/internal/scan"
)

// ScanSources lists the importable tracks in files and folders.
func (a *App) ScanSources(paths []string) ([]scan.Candidate, error) {
	if _, err := a.withProject(); err != nil {
		return nil, err
	}
	cs, err := scan.Scan(context.Background(), paths)
	if err != nil {
		return nil, err
	}
	if len(cs) == 0 {
		return nil, i18n.New("import.nothing")
	}
	return cs, nil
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
func (a *App) ImportCandidates(cands []scan.Candidate) (ImportResult, error) {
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
		if err := p.AddTracks(tracks, func(l *project.Layout) { layout.Apply(l) }); err != nil {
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
