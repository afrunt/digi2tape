package main

import (
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"

	"github.com/afrunt/digi2tape/internal/i18n"
	"github.com/afrunt/digi2tape/internal/jcard"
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

// JCardHTML renders the printable J-cards for the export preview and
// remembers the options.
func (a *App) JCardHTML(o jcard.Options) (string, error) {
	p, err := a.openProject()
	if err != nil {
		return "", err
	}
	o.Tracklist = o.Tracklist.Normalize()
	a.rememberJCard(o)
	return renderJCard(p, o), nil
}

// SaveJCard asks where to save the J-cards, writes the HTML and returns the
// path, or "" when the dialog was cancelled. OpenFile may then open it.
func (a *App) SaveJCard(o jcard.Options) (string, error) {
	p, err := a.openProject()
	if err != nil {
		return "", err
	}
	o.Tracklist = o.Tracklist.Normalize()
	a.rememberJCard(o)
	doc := renderJCard(p, o)
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:            i18n.T("app.dialog.jcardTitle"),
		DefaultDirectory: p.Dir(),
		DefaultFilename:  p.Name() + " J-card.html",
		Filters:          []runtime.FileFilter{{DisplayName: i18n.T("app.dialog.htmlFilter"), Pattern: "*.html"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	if filepath.Ext(path) == "" {
		path += ".html"
	}
	if err := a.writeSaved(path, []byte(doc)); err != nil {
		return "", err
	}
	return path, nil
}

// writeSaved writes a file and remembers it for OpenFile.
func (a *App) writeSaved(path string, b []byte) error {
	if err := os.WriteFile(path, b, 0o644); err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.saved == nil {
		a.saved = map[string]bool{}
	}
	a.saved[filepath.Clean(path)] = true
	return nil
}

// OpenFile opens a file this session saved with the OS default handler (the
// browser for a J-card, to print it). Other paths are refused.
func (a *App) OpenFile(path string) error {
	a.mu.Lock()
	ok := a.saved[filepath.Clean(path)]
	open := a.openFn
	a.mu.Unlock()
	if !ok {
		return i18n.New("app.openRefused")
	}
	if open == nil {
		open = openWithOS
	}
	return open(path)
}

func openWithOS(path string) error {
	var cmd *exec.Cmd
	switch goruntime.GOOS {
	case "darwin":
		cmd = exec.Command("open", path)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

func renderJCard(p *project.Project, o jcard.Options) string {
	l := p.Layout()
	tl := exportCassettes(l)
	cs := make([]jcard.Cassette, len(tl))
	for i, c := range tl {
		title := strings.TrimSpace(c.Label)
		if title == "" {
			title = i18n.T("jcard.cassette", i+1)
		}
		cs[i] = jcard.Cassette{Title: title, Type: string(l.Cassettes[i].Type), A: c.A, B: c.B}
	}
	return jcard.Render(p.Name(), cs, o, jcard.Text{Lang: i18n.Locale(), SideA: i18n.T("jcard.sideA"), SideB: i18n.T("jcard.sideB")})
}

// rememberJCard saves the J-card options only when they changed.
func (a *App) rememberJCard(o jcard.Options) {
	a.settingsMu.Lock()
	defer a.settingsMu.Unlock()
	cfg := a.settings.Load()
	if cfg.Export == o.Tracklist && cfg.JCardTapeType == o.TapeType {
		return
	}
	cfg.Export, cfg.JCardTapeType = o.Tracklist, o.TapeType
	_ = a.settings.Save(cfg)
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
				ts = append(ts, tracklist.Track{Title: t.Title, Artist: t.Artist, DurationMs: t.PlayMs()})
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
