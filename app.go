package main

import (
	"context"
	"math"
	"os"
	"path/filepath"
	goruntime "runtime"
	"slices"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/afrunt/digi2tape/internal/appdata"
	"github.com/afrunt/digi2tape/internal/audio"
	"github.com/afrunt/digi2tape/internal/i18n"
	"github.com/afrunt/digi2tape/internal/project"
	"github.com/afrunt/digi2tape/internal/settings"
	"github.com/afrunt/digi2tape/internal/sideplayer"
	"github.com/afrunt/digi2tape/internal/tape"
)

// App is the object bound to the frontend. All exported methods are callable
// from JavaScript; returned errors reach the UI as rejected promises.
type App struct {
	ctx context.Context

	data     appdata.Dir
	settings *settings.Store
	// settingsMu makes load-modify-save of settings atomic across bindings.
	settingsMu sync.Mutex
	recents    *project.Recents
	src        audio.Source
	player     *sideplayer.Session
	// playing names the side a session plays, for the record window.
	playing sideRef

	mu     sync.Mutex
	proj   *project.Project
	job    context.CancelFunc // running import or Save As, if any
	quitOK bool
	// saved lists the files this session wrote, the only ones OpenFile opens.
	saved map[string]bool
	// openFn opens a file with the OS default handler (replaced in tests).
	openFn func(path string) error

	menuMu      sync.Mutex // guards the menu item pointers
	projectOnly []*menu.MenuItem
}

type sideRef struct {
	CassetteID string `json:"cassetteId"`
	Side       string `json:"side"`
}

// Progress is the payload of the "progress" event.
type Progress struct {
	Kind  string `json:"kind"` // "import", "saveAs" or "trim"
	Done  int64  `json:"done"`
	Total int64  `json:"total"`
	Label string `json:"label"`
}

// QuitRequest is the payload of the "quit-request" event.
type QuitRequest struct {
	Dirty   bool `json:"dirty"`
	Playing bool `json:"playing"`
	Job     bool `json:"job"`
}

// NewApp creates the app with data under ~/.digi2tape.
func NewApp() *App {
	dir, err := appdata.Default()
	if err != nil {
		dir = appdata.Dir{Path: filepath.Join(".", appdata.DirName)}
	}
	store := settings.NewStore(dir)
	i18n.SetLocale(store.Load().Language)
	return &App{data: dir, settings: store, recents: project.NewRecents(dir)}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	_ = a.data.Ensure()
	src, err := audio.NewMalgoSource()
	if err != nil {
		a.src = unavailableSource{err}
	} else {
		a.src = src
	}
	a.player = sideplayer.NewSession(a.src, sideplayer.SystemInhibitor{}, sideplayer.Handlers{
		OnEnd:            a.playbackEnded,
		OnMonitorStopped: func(err error) { a.emit("monitor-stopped", i18n.T("side.monitorStopped", err)) },
		OnWarning:        func(err error) { a.emit("warning", err.Error()) },
	})
	a.restoreWindow()
}

func (a *App) emit(name string, data ...any) {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, name, data...)
	}
}

// screenWidths returns the widths of the connected screens and the tallest height.
func (a *App) screenWidths() (widths []int, maxH int) {
	screens, err := runtime.ScreenGetAll(a.ctx)
	if err != nil {
		return nil, 0
	}
	for _, s := range screens {
		widths = append(widths, s.Width)
		maxH = max(maxH, s.Height)
	}
	return widths, maxH
}

// restoreWindow applies the saved position and maximised state; the size was
// already used as the initial window size.
func (a *App) restoreWindow() {
	w := a.settings.Load().Window
	if w == nil {
		return
	}
	if widths, maxH := a.screenWidths(); len(widths) > 0 && settings.Visible(w.Rect, widths, maxH) {
		runtime.WindowSetPosition(a.ctx, w.X, w.Y)
	}
	if w.Maximised {
		runtime.WindowMaximise(a.ctx)
	}
}

// saveWindow remembers the main window geometry; a maximised window keeps its
// last normal geometry.
func (a *App) saveWindow() {
	if a.ctx == nil || runtime.WindowIsMinimised(a.ctx) || runtime.WindowIsFullscreen(a.ctx) {
		return
	}
	a.settingsMu.Lock()
	defer a.settingsMu.Unlock()
	cfg := a.settings.Load()
	win := settings.Window{}
	if cfg.Window != nil {
		win = *cfg.Window
	}
	win.Maximised = runtime.WindowIsMaximised(a.ctx)
	if !win.Maximised {
		x, y := runtime.WindowGetPosition(a.ctx)
		w, h := runtime.WindowGetSize(a.ctx)
		win.Rect = settings.Rect{X: x, Y: y, W: w, H: h}
	}
	cfg.Window = &win
	_ = a.settings.Save(cfg)
}

func (a *App) shutdown(_ context.Context) {
	if a.player != nil {
		a.player.Stop()
	}
	a.CancelJob()
	for i := 0; i < 40 && a.jobRunning(); i++ {
		time.Sleep(50 * time.Millisecond)
	}
	if a.src != nil {
		a.src.Close()
	}
}

// ---- settings ----

// GetSettings returns the saved preferences.
func (a *App) GetSettings() settings.Settings { return a.settings.Load() }

func (a *App) updateSettings(fn func(*settings.Settings)) error {
	a.settingsMu.Lock()
	defer a.settingsMu.Unlock()
	cfg := a.settings.Load()
	fn(&cfg)
	return a.settings.Save(cfg)
}

// SetLanguage persists the UI language ("en" or "uk"), switches the backend
// texts and rebuilds the native menu.
func (a *App) SetLanguage(lang string) error {
	if !i18n.Valid(lang) {
		return i18n.New("app.unsupportedLanguage")
	}
	if err := a.updateSettings(func(s *settings.Settings) { s.Language = lang }); err != nil {
		return err
	}
	i18n.SetLocale(lang)
	if a.ctx != nil {
		runtime.MenuSetApplicationMenu(a.ctx, a.buildMenu())
		runtime.MenuUpdateApplicationMenu(a.ctx)
	}
	return nil
}

// SetTheme persists the UI theme ("dark" or "light").
func (a *App) SetTheme(theme string) error {
	if theme != "dark" && theme != "light" {
		return i18n.New("app.unsupportedTheme")
	}
	return a.updateSettings(func(s *settings.Settings) { s.Theme = theme })
}

// SetFontScale persists the UI text size in percent (100 to 150, steps of 10).
func (a *App) SetFontScale(percent int) error {
	if percent < settings.MinFontScale || percent > settings.MaxFontScale || percent%10 != 0 {
		return i18n.New("app.unsupportedFontScale")
	}
	return a.updateSettings(func(s *settings.Settings) { s.FontScale = percent })
}

// SetDefaultTape remembers the cassette type offered first.
func (a *App) SetDefaultTape(t tape.Type) error {
	if !t.Valid() {
		return i18n.New("project.badTapeType")
	}
	return a.updateSettings(func(s *settings.Settings) { s.DefaultTape = t })
}

// SetCountdown remembers whether a countdown runs before a side plays and
// how long it is (1 to 30 seconds).
func (a *App) SetCountdown(on bool, seconds int) error {
	if seconds < settings.MinCountdownSec || seconds > settings.MaxCountdownSec {
		return i18n.New("app.unsupportedCountdown")
	}
	return a.updateSettings(func(s *settings.Settings) { s.CountdownOn, s.CountdownSec = on, seconds })
}

// SetCalibration stores the calibration tone and the deck output trim.
func (a *App) SetCalibration(hz, dbfs int, trimDB float64) error {
	if !slices.Contains(settings.ToneFreqs, hz) || !slices.Contains(settings.ToneLevels, dbfs) {
		return i18n.New("side.badTone")
	}
	if math.IsNaN(trimDB) || trimDB < settings.MinOutputTrimDB || trimDB > settings.MaxOutputTrimDB {
		return i18n.New("side.badTrim", int(settings.MinOutputTrimDB), int(settings.MaxOutputTrimDB))
	}
	return a.updateSettings(func(s *settings.Settings) { s.ToneHz, s.ToneDBFS, s.OutputTrimDB = hz, dbfs, trimDB })
}

// SetUnassignedCollapsed remembers whether the Unassigned panel is folded.
func (a *App) SetUnassignedCollapsed(on bool) error {
	return a.updateSettings(func(s *settings.Settings) { s.UnassignedCollapsed = on })
}

// TapeTypes lists the cassette types with their side length.
func (a *App) TapeTypes() []TapeInfo {
	var out []TapeInfo
	for _, t := range tape.Types() {
		out = append(out, TapeInfo{Type: t, SideMs: t.SideMs()})
	}
	return out
}

// TapeInfo describes a cassette type.
type TapeInfo struct {
	Type   tape.Type `json:"type"`
	SideMs int64     `json:"sideMs"`
}

// ---- jobs ----

// beginJob reserves the single long-running job slot (import or Save As).
func (a *App) beginJob() (context.Context, func(), error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.job != nil || a.proj == nil {
		return nil, nil, i18n.New("app.waitForTheCurrentOperation")
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.job = cancel
	return ctx, func() {
		cancel()
		a.mu.Lock()
		a.job = nil
		a.mu.Unlock()
	}, nil
}

func (a *App) jobRunning() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.job != nil
}

// CancelJob cancels a running import or Save As.
func (a *App) CancelJob() {
	a.mu.Lock()
	cancel := a.job
	a.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// sidePlaying reports whether a side (not a preview) is playing.
func (a *App) sidePlaying() bool {
	return a.player != nil && a.player.Playing() && a.player.State().Kind != sideplayer.KindPreview
}

// editable returns the open project when it may be changed: no job runs and
// no side plays. A running preview keeps playing.
func (a *App) editable() (*project.Project, error) {
	p, err := a.withProject()
	if err != nil {
		return nil, err
	}
	if a.jobRunning() {
		return nil, i18n.New("app.waitForTheCurrentOperation")
	}
	if a.sidePlaying() {
		return nil, i18n.New("app.stopPlaybackFirst")
	}
	return p, nil
}

// ready is editable for changes that may replace track files (undo, redo,
// discard, import, Save As): a running preview is stopped.
func (a *App) ready() (*project.Project, error) {
	p, err := a.editable()
	if err != nil {
		return nil, err
	}
	a.stopPreview()
	return p, nil
}

func (a *App) withProject() (*project.Project, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.proj == nil {
		return nil, i18n.New("app.noProjectIsOpen")
	}
	return a.proj, nil
}

// ---- projects ----

// CreateProject makes the chosen folder a new project and opens it.
func (a *App) CreateProject(dir, name string) (ProjectView, error) {
	if err := a.canSwitch(); err != nil {
		return a.CurrentProject(), err
	}
	p, err := project.Create(dir, name)
	if err != nil {
		return a.CurrentProject(), err
	}
	return a.activate(p), nil
}

// OpenProject opens an existing project directory.
func (a *App) OpenProject(dir string) (ProjectView, error) {
	if err := a.canSwitch(); err != nil {
		return a.CurrentProject(), err
	}
	p, err := project.Open(dir)
	if err != nil {
		return a.CurrentProject(), err
	}
	return a.activate(p), nil
}

func (a *App) canSwitch() error {
	if a.jobRunning() {
		return i18n.New("app.waitForTheCurrentOperation")
	}
	if a.sidePlaying() {
		return i18n.New("app.stopPlaybackFirst")
	}
	return nil
}

func (a *App) activate(p *project.Project) ProjectView {
	if a.player != nil {
		a.stopPreview()
		a.player.Stop()
	}
	a.mu.Lock()
	old := a.proj
	a.proj = p
	a.mu.Unlock()
	if old != nil {
		old.Close()
	}
	_ = a.recents.Touch(p.Dir(), p.Name())
	a.updateMenu()
	return a.CurrentProject()
}

// CloseProject drops unsaved changes and returns to the start screen.
func (a *App) CloseProject() error {
	if err := a.canSwitch(); err != nil {
		return err
	}
	if a.player != nil {
		a.stopPreview()
		a.player.Stop()
	}
	a.mu.Lock()
	p := a.proj
	a.proj = nil
	a.mu.Unlock()
	if p != nil {
		p.Close()
	}
	a.updateMenu()
	return nil
}

// SaveProject writes the project: imported audio is committed and the
// descriptor is replaced.
func (a *App) SaveProject() (ProjectView, error) {
	p, err := a.withProject()
	if err != nil {
		return a.CurrentProject(), err
	}
	if a.jobRunning() {
		return a.CurrentProject(), i18n.New("app.waitForTheCurrentOperation")
	}
	if err := p.Save(); err != nil {
		return a.CurrentProject(), err
	}
	_ = a.recents.SyncName(p.Dir(), p.Name())
	return a.CurrentProject(), nil
}

// DiscardChanges returns to the last saved state.
func (a *App) DiscardChanges() (ProjectView, error) {
	p, err := a.ready()
	if err != nil {
		return a.CurrentProject(), err
	}
	p.Discard()
	return a.CurrentProject(), nil
}

// SaveProjectAs copies the project, with unsaved changes, into an empty
// folder and continues there. The original keeps its last saved state.
func (a *App) SaveProjectAs(dir, name string) (ProjectView, error) {
	p, err := a.ready()
	if err != nil {
		return a.CurrentProject(), err
	}
	ctx, done, err := a.beginJob()
	if err != nil {
		return a.CurrentProject(), err
	}
	err = p.SaveAs(ctx, dir, name, func(d, t int64) {
		a.emit("progress", Progress{Kind: "saveAs", Done: d, Total: t})
	})
	done()
	if err != nil {
		return a.CurrentProject(), err
	}
	_ = a.recents.Touch(p.Dir(), p.Name())
	return a.CurrentProject(), nil
}

// Undo reverts the last change.
func (a *App) Undo() (ProjectView, error) {
	p, err := a.ready()
	if err != nil {
		return a.CurrentProject(), err
	}
	err = p.Undo()
	return a.CurrentProject(), err
}

// Redo repeats the last undone change.
func (a *App) Redo() (ProjectView, error) {
	p, err := a.ready()
	if err != nil {
		return a.CurrentProject(), err
	}
	err = p.Redo()
	return a.CurrentProject(), err
}

// RecentProjects lists recently opened projects.
func (a *App) RecentProjects() []project.RecentEntry { return a.recents.List() }

// RemoveRecent forgets a recent project entry.
func (a *App) RemoveRecent(path string) error { return a.recents.Remove(path) }

// ---- dialogs ----

// ChooseFolder shows a native folder picker; it returns "" when cancelled.
// purpose ("import", "projectParent" or "project") selects the remembered
// folder the picker opens in and updates it after a pick.
func (a *App) ChooseFolder(title, purpose string) (string, error) {
	opts := runtime.OpenDialogOptions{Title: title, CanCreateDirectories: purpose != settings.FolderImport}
	if d := a.settings.Load().StartFolder(purpose); d != "" {
		if fi, err := os.Stat(d); err == nil && fi.IsDir() {
			opts.DefaultDirectory = d
		}
	}
	dir, err := runtime.OpenDirectoryDialog(a.ctx, opts)
	if err != nil || dir == "" {
		return dir, err
	}
	a.rememberFolder(purpose, dir, false)
	return dir, nil
}

func (a *App) rememberFolder(purpose, chosen string, isFile bool) {
	a.settingsMu.Lock()
	defer a.settingsMu.Unlock()
	cfg := a.settings.Load()
	if cfg.RememberFolder(purpose, chosen, isFile) {
		_ = a.settings.Save(cfg) // a lost preference must not fail the pick
	}
}

// ChooseImportFiles shows a native multi-file picker for audio and cue files.
func (a *App) ChooseImportFiles() ([]string, error) {
	opts := runtime.OpenDialogOptions{
		Title:   i18n.T("app.dialog.importTitle"),
		Filters: []runtime.FileFilter{{DisplayName: i18n.T("app.dialog.audioFilter"), Pattern: "*.mp3;*.wav;*.flac;*.ogg;*.cue;*.m3u;*.m3u8;*.pls"}},
	}
	if d := a.settings.Load().StartFolder(settings.FolderImport); d != "" {
		if fi, err := os.Stat(d); err == nil && fi.IsDir() {
			opts.DefaultDirectory = d
		}
	}
	files, err := runtime.OpenMultipleFilesDialog(a.ctx, opts)
	if err != nil || len(files) == 0 {
		return []string{}, err
	}
	a.rememberFolder(settings.FolderImport, files[0], true)
	return files, nil
}

// ChooseImportFolder shows a native folder picker for importing a folder.
func (a *App) ChooseImportFolder() (string, error) {
	return a.ChooseFolder(i18n.T("app.dialog.importFolderTitle"), settings.FolderImport)
}

// unavailableSource is used when the audio backend cannot start, so the UI
// can still open and show the error.
type unavailableSource struct{ err error }

func (u unavailableSource) CaptureDevices() ([]audio.Device, error) { return nil, u.err }
func (u unavailableSource) OpenCapture(string, audio.Format, func([]byte), func()) (audio.Stream, error) {
	return nil, u.err
}
func (u unavailableSource) PlaybackDevices() ([]audio.Device, error) { return nil, u.err }
func (u unavailableSource) OpenPlayback(string, audio.Format, func([]byte), func()) (audio.Stream, error) {
	return nil, u.err
}
func (u unavailableSource) Close() {}

// ---- menu and quit ----

// buildMenu creates the application menu. Project items act only while a
// project is open; they reach the page as events.
func (a *App) buildMenu() *menu.Menu {
	a.mu.Lock()
	open := a.proj != nil
	a.mu.Unlock()
	emit := func(name string) menu.Callback {
		return func(*menu.CallbackData) { a.emit(name) }
	}
	file := menu.NewMenu()
	a.menuMu.Lock()
	file.AddText(i18n.T("app.menu.new"), keys.CmdOrCtrl("n"), emit("menu:new"))
	file.AddText(i18n.T("app.menu.open"), keys.CmdOrCtrl("o"), emit("menu:open"))
	file.AddSeparator()
	items := []*menu.MenuItem{
		file.AddText(i18n.T("app.menu.save"), keys.CmdOrCtrl("s"), emit("menu:save")),
		file.AddText(i18n.T("app.menu.saveAs"), keys.Combo("s", keys.CmdOrCtrlKey, keys.ShiftKey), emit("menu:saveAs")),
		file.AddText(i18n.T("app.menu.close"), keys.CmdOrCtrl("w"), emit("menu:close")),
	}
	file.AddSeparator()
	items = append(items,
		file.AddText(i18n.T("app.menu.importFiles"), keys.CmdOrCtrl("i"), emit("menu:importFiles")),
		file.AddText(i18n.T("app.menu.importFolder"), keys.Combo("i", keys.CmdOrCtrlKey, keys.ShiftKey), emit("menu:importFolder")),
	)
	file.AddSeparator()
	items = append(items,
		file.AddText(i18n.T("app.menu.redistribute"), keys.Combo("r", keys.CmdOrCtrlKey, keys.ShiftKey), emit("menu:redistribute")),
		file.AddText(i18n.T("app.menu.export"), keys.CmdOrCtrl("e"), emit("menu:export")),
	)
	for _, it := range items {
		it.Disabled = !open
	}
	a.projectOnly = items
	a.menuMu.Unlock()

	root := menu.NewMenu()
	if goruntime.GOOS == "darwin" {
		root.Append(menu.AppMenu())
	}
	root.Append(menu.SubMenu(i18n.T("app.menu.file"), file))
	root.Append(menu.SubMenu(i18n.T("app.menu.edit"), a.buildEditMenu()))
	return root
}

// buildEditMenu holds Undo and Redo on every platform. The shortcuts are
// handled only here and reach the page as events, so a change never runs
// twice. macOS also needs the text commands the native Edit menu provides.
func (a *App) buildEditMenu() *menu.Menu {
	emit := func(name string) menu.Callback {
		return func(*menu.CallbackData) { a.emit(name) }
	}
	m := menu.NewMenu()
	m.AddText(i18n.T("app.menu.undo"), keys.CmdOrCtrl("z"), emit("menu:undo"))
	if goruntime.GOOS == "darwin" {
		m.AddText(i18n.T("app.menu.redo"), keys.Combo("z", keys.CmdOrCtrlKey, keys.ShiftKey), emit("menu:redo"))
		m.AddSeparator()
		m.AddText(i18n.T("app.menu.cut"), keys.CmdOrCtrl("x"), emit("menu:cut"))
		m.AddText(i18n.T("app.menu.copy"), keys.CmdOrCtrl("c"), emit("menu:copy"))
		m.AddText(i18n.T("app.menu.paste"), keys.CmdOrCtrl("v"), emit("menu:paste"))
		m.AddText(i18n.T("app.menu.selectAll"), keys.CmdOrCtrl("a"), emit("menu:selectAll"))
	} else {
		m.AddText(i18n.T("app.menu.redo"), keys.CmdOrCtrl("y"), emit("menu:redo"))
	}
	return m
}

func (a *App) updateMenu() {
	if a.ctx == nil {
		return
	}
	a.mu.Lock()
	open := a.proj != nil
	a.mu.Unlock()
	a.menuMu.Lock()
	for _, it := range a.projectOnly {
		it.Disabled = !open
	}
	a.menuMu.Unlock()
	runtime.MenuUpdateApplicationMenu(a.ctx)
}

// beforeClose keeps the window open while there is unsaved or running work
// and asks the UI what to do.
func (a *App) beforeClose(_ context.Context) bool {
	a.saveWindow()
	a.mu.Lock()
	ok, p := a.quitOK, a.proj
	a.mu.Unlock()
	if ok {
		return false
	}
	req := QuitRequest{Playing: a.sidePlaying(), Job: a.jobRunning()}
	if p != nil {
		req.Dirty = p.Dirty()
	}
	if !req.Dirty && !req.Playing && !req.Job {
		return false
	}
	a.emit("quit-request", req)
	return true
}

// ConfirmQuit completes a quit the UI approved. action is "save" (save the
// project first) or "discard". Playback stops and a running job is cancelled.
func (a *App) ConfirmQuit(action string) error {
	if a.player != nil {
		a.player.Stop()
	}
	a.CancelJob()
	for i := 0; i < 100 && a.jobRunning(); i++ {
		time.Sleep(20 * time.Millisecond)
	}
	if p, err := a.withProject(); err == nil {
		if action == "save" {
			if _, err := a.SaveProject(); err != nil {
				return err
			}
		} else {
			p.Discard()
		}
	}
	a.mu.Lock()
	a.quitOK = true
	a.mu.Unlock()
	runtime.Quit(a.ctx)
	return nil
}
