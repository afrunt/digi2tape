// Package settings persists the user's preferences.
package settings

import (
	"math"
	"path/filepath"
	"slices"

	"github.com/afrunt/digi2tape/internal/appdata"
	"github.com/afrunt/digi2tape/internal/tape"
	"github.com/afrunt/digi2tape/internal/tracklist"
)

const fileName = "settings.json"

// Allowed UI text size range in percent.
const (
	MinFontScale = 100
	MaxFontScale = 150
)

// Allowed countdown length in seconds.
const (
	MinCountdownSec     = 1
	MaxCountdownSec     = 30
	DefaultCountdownSec = 5
)

// Settings are restored on the next launch. The monitor's on/off state is
// deliberately absent: it is off at every start.
type Settings struct {
	// OutputDeviceName is the output that feeds the deck; empty follows the
	// system default output.
	OutputDeviceName string `json:"outputDeviceName"`
	// MonitorDeviceName is the chosen monitor output (headphones); empty
	// follows the system default output.
	MonitorDeviceName string `json:"monitorDeviceName"`
	// PreviewDeviceName is the output for listening to single tracks in the
	// main window; empty follows the system default output.
	PreviewDeviceName string `json:"previewDeviceName"`
	// Language is the UI language, "en" or "uk"; anything else means "en".
	Language string `json:"language"`
	// Theme is the UI theme, "dark" or "light"; anything else means "dark".
	Theme string `json:"theme"`
	// FontScale is the UI text size in percent, 100 to 150.
	FontScale int `json:"fontScale"`
	// Window is the main window as it was left; nil means use the defaults.
	Window *Window `json:"window,omitempty"`
	// LastImportDir and LastProjectDir are where the pickers open next time.
	LastImportDir  string `json:"lastImportDir,omitempty"`
	LastProjectDir string `json:"lastProjectDir,omitempty"`
	// DefaultTape is the cassette type offered first.
	DefaultTape tape.Type `json:"defaultTape"`
	// CountdownOn runs a countdown before a side plays; off by default.
	CountdownOn bool `json:"countdownOn"`
	// CountdownSec is the countdown length, 1 to 30 seconds.
	CountdownSec int `json:"countdownSec"`
	// UnassignedCollapsed keeps the Unassigned panel folded to a strip.
	UnassignedCollapsed bool `json:"unassignedCollapsed,omitempty"`
	// Export holds the last options of the text export.
	Export tracklist.Options `json:"export"`
	// JCardTapeType prints the cassette type on the J-card spine.
	JCardTapeType bool `json:"jcardTapeType"`
	// ToneHz and ToneDBFS are the last calibration tone (400/1000/10000 Hz,
	// -20/-10/0 dBFS).
	ToneHz   int `json:"toneHz"`
	ToneDBFS int `json:"toneDbfs"`
	// OutputTrimDB is added to side and tone playback on the deck output,
	// -20 to +6 dB; it is the same for all projects.
	OutputTrimDB float64 `json:"outputTrimDb"`
}

// Calibration choices and output trim range.
var (
	ToneFreqs  = []int{400, 1000, 10000}
	ToneLevels = []int{-20, -10, 0}
)

const (
	DefaultToneHz   = 1000
	DefaultToneDBFS = -10
	MinOutputTrimDB = -20.0
	MaxOutputTrimDB = 6.0
)

// Folder picker purposes.
const (
	FolderImport        = "import"
	FolderProjectParent = "projectParent"
	FolderProject       = "project"
)

// StartFolder is the remembered folder a picker for purpose opens in.
func (s Settings) StartFolder(purpose string) string {
	switch purpose {
	case FolderImport:
		return s.LastImportDir
	case FolderProjectParent, FolderProject:
		return s.LastProjectDir
	}
	return ""
}

// RememberFolder records the folder chosen for purpose and reports whether
// anything changed. A chosen project folder or import file remembers its
// parent, so the next picker opens next to it.
func (s *Settings) RememberFolder(purpose, chosen string, isFile bool) bool {
	if chosen == "" {
		return false
	}
	var dst *string
	switch purpose {
	case FolderImport:
		dst = &s.LastImportDir
		if isFile {
			chosen = filepath.Dir(chosen)
		}
	case FolderProjectParent:
		dst = &s.LastProjectDir
	case FolderProject:
		dst, chosen = &s.LastProjectDir, filepath.Dir(chosen)
	default:
		return false
	}
	if *dst == chosen {
		return false
	}
	*dst = chosen
	return true
}

// Minimum main window size, matching the window options.
const (
	MinWindowWidth  = 960
	MinWindowHeight = 640
)

// Rect is a position and size in whole pixels.
type Rect struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

// Window is the main window geometry. Rect holds the last normal (not
// maximised) geometry.
type Window struct {
	Rect
	Maximised bool `json:"maximised"`
}

// Visible reports whether a window at r still has a usable part on screen.
// Wails gives screen sizes but not their origins, so the screens are treated
// as one row starting at 0 and the check stays generous.
func Visible(r Rect, screenWidths []int, maxHeight int) bool {
	total := 0
	for _, w := range screenWidths {
		total += w
	}
	const keep = 100
	return r.X+r.W >= keep && r.X <= total-keep && r.Y >= -r.H+40 && r.Y <= maxHeight-40
}

// Defaults are used when nothing valid is stored.
func Defaults() Settings {
	return Settings{Language: "en", Theme: "dark", FontScale: 100, DefaultTape: tape.C90, CountdownSec: DefaultCountdownSec, Export: tracklist.Defaults(),
		ToneHz: DefaultToneHz, ToneDBFS: DefaultToneDBFS}
}

// Normalize replaces unsupported values with defaults.
func (s Settings) Normalize() Settings {
	d := Defaults()
	if s.Language != "en" && s.Language != "uk" {
		s.Language = d.Language
	}
	if s.Theme != "dark" && s.Theme != "light" {
		s.Theme = d.Theme
	}
	s.FontScale = min(max(s.FontScale, MinFontScale), MaxFontScale)
	if s.Window != nil && (s.Window.W < MinWindowWidth || s.Window.H < MinWindowHeight) {
		s.Window.W = max(s.Window.W, MinWindowWidth)
		s.Window.H = max(s.Window.H, MinWindowHeight)
	}
	if !s.DefaultTape.Valid() {
		s.DefaultTape = d.DefaultTape
	}
	if s.CountdownSec < MinCountdownSec || s.CountdownSec > MaxCountdownSec {
		s.CountdownSec = d.CountdownSec
	}
	s.Export = s.Export.Normalize()
	if !slices.Contains(ToneFreqs, s.ToneHz) {
		s.ToneHz = d.ToneHz
	}
	if !slices.Contains(ToneLevels, s.ToneDBFS) {
		s.ToneDBFS = d.ToneDBFS
	}
	if math.IsNaN(s.OutputTrimDB) {
		s.OutputTrimDB = 0
	}
	s.OutputTrimDB = min(max(s.OutputTrimDB, MinOutputTrimDB), MaxOutputTrimDB)
	return s
}

// Store loads and saves Settings in an app data directory.
type Store struct{ dir appdata.Dir }

// NewStore creates a store backed by dir.
func NewStore(dir appdata.Dir) *Store { return &Store{dir: dir} }

// Load returns stored settings, or defaults when the file is missing or corrupt.
func (s *Store) Load() Settings {
	v := Defaults()
	if err := appdata.ReadJSON(s.dir.File(fileName), &v); err != nil {
		return Defaults()
	}
	return v.Normalize()
}

// Save persists settings.
func (s *Store) Save(v Settings) error {
	if err := s.dir.Ensure(); err != nil {
		return err
	}
	return appdata.WriteJSON(s.dir.File(fileName), v.Normalize())
}
