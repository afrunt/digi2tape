package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/afrunt/digi2tape/internal/i18n"
	"github.com/afrunt/digi2tape/internal/project"
	"github.com/afrunt/digi2tape/internal/tracklist"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// ExportText renders the cassettes as a mixtape-style track list for the
// export preview and remembers the options.
func (a *App) ExportText(o tracklist.Options) (string, error) {
	p, err := a.openProject()
	if err != nil {
		return "", err
	}
	o = o.Normalize()
	a.rememberExport(o)
	return tracklist.Render(exportCassettes(p.Layout()), o), nil
}

// SaveExportText asks where to save the track list and writes it as UTF-8
// text. It returns the path, or "" when the dialog was cancelled.
func (a *App) SaveExportText(o tracklist.Options) (string, error) {
	p, err := a.openProject()
	if err != nil {
		return "", err
	}
	o = o.Normalize()
	a.rememberExport(o)
	text := tracklist.Render(exportCassettes(p.Layout()), o)
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:            i18n.T("app.dialog.exportTitle"),
		DefaultDirectory: p.Dir(),
		DefaultFilename:  p.Name() + ".txt",
		Filters:          []runtime.FileFilter{{DisplayName: i18n.T("app.dialog.textFilter"), Pattern: "*.txt"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	if filepath.Ext(path) == "" {
		path += ".txt"
	}
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		return "", err
	}
	return path, nil
}

func (a *App) openProject() (*project.Project, error) {
	a.mu.Lock()
	p := a.proj
	a.mu.Unlock()
	if p == nil {
		return nil, i18n.New("app.noProjectIsOpen")
	}
	return p, nil
}

// rememberExport saves the options only when they changed, so previews do
// not rewrite the settings file.
func (a *App) rememberExport(o tracklist.Options) {
	a.settingsMu.Lock()
	defer a.settingsMu.Unlock()
	cfg := a.settings.Load()
	if cfg.Export == o {
		return
	}
	cfg.Export = o
	_ = a.settings.Save(cfg) // a lost preference must not fail the export
}

func exportCassettes(l project.Layout) []tracklist.Cassette {
	out := make([]tracklist.Cassette, 0, len(l.Cassettes))
	side := func(ids []string) []tracklist.Track {
		ts := make([]tracklist.Track, 0, len(ids))
		for _, id := range ids {
			if t := l.Track(id); t != nil {
				ts = append(ts, tracklist.Track{Title: t.Title, Artist: t.Artist, DurationMs: t.DurationMs})
			}
		}
		return ts
	}
	for _, c := range l.Cassettes {
		out = append(out, tracklist.Cassette{
			Label:   c.Label,
			Minutes: int(c.Type.SideMs() * 2 / 60000),
			A:       side(c.Sides.A.TrackIDs),
			B:       side(c.Sides.B.TrackIDs),
		})
	}
	return out
}
