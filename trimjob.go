package main

import (
	"context"
	"errors"

	"github.com/afrunt/digi2tape/internal/i18n"
	"github.com/afrunt/digi2tape/internal/project"
	"github.com/afrunt/digi2tape/internal/wav"
)

// Silence detection: 10 ms RMS windows, silent at or below -50 dBFS, keeping
// 100 ms of the silence before and after the audible range.
const (
	silenceWindowMs  = 10
	silenceThreshold = -50
	silencePadMs     = 100
)

// SilenceResult is the suggested trim of one track.
type SilenceResult struct {
	TrimStartMs int64 `json:"trimStartMs"`
	TrimEndMs   int64 `json:"trimEndMs"`
	// Silent is true when the whole track is below the threshold.
	Silent bool `json:"silent"`
}

func (a *App) detect(ctx context.Context, p *project.Project, t project.Track) (SilenceResult, error) {
	if p.Missing(t.ID) {
		return SilenceResult{}, i18n.New("side.missing", 1)
	}
	env, err := wav.Envelope(ctx, p.TrackPath(t.ID), silenceWindowMs)
	if err != nil {
		return SilenceResult{}, err
	}
	s, e, silent := wav.SilenceBounds(env, silenceWindowMs, t.DurationMs, silenceThreshold, silencePadMs)
	return SilenceResult{TrimStartMs: s, TrimEndMs: e, Silent: silent}, nil
}

// DetectSilence suggests the trim of one track from its leading and trailing
// silence. Nothing is changed.
func (a *App) DetectSilence(trackID string) (SilenceResult, error) {
	p, err := a.withProject()
	if err != nil {
		return SilenceResult{}, err
	}
	l := p.Layout()
	t := l.Track(trackID)
	if t == nil {
		return SilenceResult{}, i18n.New("project.unknownTrack")
	}
	return a.detect(context.Background(), p, *t)
}

// TrimResult reports a TrimSilence run.
type TrimResult struct {
	Project ProjectView `json:"project"`
	Trimmed int         `json:"trimmed"`
	// Messages holds one line per skipped track and the cancel notice.
	Messages []string `json:"messages"`
}

var errNothingTrimmed = errors.New("nothing trimmed")

// TrimSilence trims the leading and trailing silence of the tracks in the
// background (progress events, CancelJob stops it). The files are analyzed
// first; the trims are then applied as one undo step, keeping the fades.
// Tracks that are silent, missing, on a locked side or whose fades would no
// longer fit are skipped. A cancelled run changes nothing.
func (a *App) TrimSilence(ids []string) (TrimResult, error) {
	res := TrimResult{Messages: []string{}}
	p, err := a.editable()
	if err != nil {
		res.Project = a.CurrentProject()
		return res, err
	}
	ctx, done, err := a.beginJob()
	if err != nil {
		res.Project = a.CurrentProject()
		return res, err
	}
	l := p.Layout()
	found := map[string]SilenceResult{}
	for i, id := range ids {
		t := l.Track(id)
		if t == nil {
			continue
		}
		a.emit("progress", Progress{Kind: "trim", Done: int64(i), Total: int64(len(ids)), Label: t.Title})
		r, err := a.detect(ctx, p, *t)
		if ctx.Err() != nil {
			done()
			res.Messages = append(res.Messages, i18n.T("trim.cancelled"))
			res.Project = a.CurrentProject()
			return res, nil
		}
		switch {
		case err != nil:
			res.Messages = append(res.Messages, i18n.T("trim.failed", t.Title, err))
		case r.Silent:
			res.Messages = append(res.Messages, i18n.T("trim.silent", t.Title))
		default:
			found[id] = r
		}
	}
	done()
	v, err := a.edit(func(l *project.Layout) error {
		for _, id := range ids {
			r, ok := found[id]
			t := l.Track(id)
			if !ok || t == nil {
				continue
			}
			tr := t.Trim
			tr.TrimStartMs, tr.TrimEndMs = r.TrimStartMs, r.TrimEndMs
			if tr == t.Trim {
				continue
			}
			if err := l.SetTrackTrim(id, tr); err != nil {
				res.Messages = append(res.Messages, i18n.T("trim.skipped", t.Title, err))
				continue
			}
			res.Trimmed++
		}
		if res.Trimmed == 0 {
			return errNothingTrimmed
		}
		return nil
	})
	res.Project = v
	if errors.Is(err, errNothingTrimmed) {
		return res, nil
	}
	return res, err
}
