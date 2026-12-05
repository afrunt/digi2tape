package settings

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/afrunt/digi2tape/internal/appdata"
	"github.com/afrunt/digi2tape/internal/tape"
	"github.com/afrunt/digi2tape/internal/tracklist"
)

func TestLoadMissingAndCorruptFallBackToDefaults(t *testing.T) {
	dir := appdata.Dir{Path: filepath.Join(t.TempDir(), ".digi2tape")}
	st := NewStore(dir)
	if got := st.Load(); !reflect.DeepEqual(got, Defaults()) {
		t.Fatalf("missing: %+v", got)
	}
	_ = dir.Ensure()
	_ = os.WriteFile(dir.File("settings.json"), []byte("{not json"), 0o600)
	if got := st.Load(); !reflect.DeepEqual(got, Defaults()) {
		t.Fatalf("corrupt: %+v", got)
	}
}

func TestSaveLoadRoundTripAndNormalize(t *testing.T) {
	dir := appdata.Dir{Path: filepath.Join(t.TempDir(), ".digi2tape")}
	st := NewStore(dir)
	in := Settings{OutputDeviceName: "USB Audio", MonitorDeviceName: "Headphones", PreviewDeviceName: "Speakers", Language: "uk", Theme: "light", FontScale: 120, DefaultTape: tape.C60, LastImportDir: "/m", CountdownOn: true, CountdownSec: 12, UnassignedCollapsed: true, Export: tracklist.Options{IncludeArtist: true, Numbering: tracklist.NumberPerSide, Labels: true}, ToneHz: 400, ToneDBFS: -20, OutputTrimDB: -1.5}
	if err := st.Save(in); err != nil {
		t.Fatal(err)
	}
	if got := st.Load(); !reflect.DeepEqual(got, in) {
		t.Fatalf("got %+v", got)
	}
	_ = st.Save(Settings{Language: "fr", Theme: "blue", FontScale: 300, DefaultTape: "C120", CountdownSec: 31})
	if got := st.Load(); got.Language != "en" || got.Theme != "dark" || got.FontScale != 150 || got.DefaultTape != tape.C90 || got.CountdownSec != DefaultCountdownSec || got.Export.Numbering != tracklist.NumberContinuous {
		t.Fatalf("not normalized: %+v", got)
	}
}

func TestLoadOldExportOptionsKeepsTrackDurations(t *testing.T) {
	dir := appdata.Dir{Path: filepath.Join(t.TempDir(), ".digi2tape")}
	_ = dir.Ensure()
	_ = os.WriteFile(dir.File("settings.json"), []byte(`{"export":{"includeArtist":true,"numbering":"perSide","header":false,"labels":true}}`), 0o600)
	got := NewStore(dir).Load().Export
	if !got.TrackDurations || !got.TrackNumbers || !got.IncludeArtist || got.Header {
		t.Fatalf("export: %+v", got)
	}
}

func TestAtomicWriteLeavesNoTempFiles(t *testing.T) {
	dir := appdata.Dir{Path: t.TempDir()}
	_ = NewStore(dir).Save(Defaults())
	entries, _ := os.ReadDir(dir.Path)
	if len(entries) != 1 {
		t.Fatalf("entries: %v", entries)
	}
}

func TestWindowNormalizeAndVisible(t *testing.T) {
	s := Settings{Window: &Window{Rect: Rect{X: 10, Y: 10, W: 100, H: 100}}}.Normalize()
	if s.Window.W != MinWindowWidth || s.Window.H != MinWindowHeight {
		t.Fatalf("window not raised to the minimum: %+v", s.Window)
	}
	screens := []int{1920, 1440}
	cases := []struct {
		r    Rect
		want bool
	}{
		{Rect{X: 100, Y: 50, W: 1100, H: 760}, true},
		{Rect{X: 2000, Y: 0, W: 1100, H: 760}, true},
		{Rect{X: 5000, Y: 0, W: 1100, H: 760}, false},
		{Rect{X: -2000, Y: 0, W: 1100, H: 760}, false},
		{Rect{X: 100, Y: 2000, W: 1100, H: 760}, false},
	}
	for _, c := range cases {
		if got := Visible(c.r, screens, 1080); got != c.want {
			t.Errorf("Visible(%+v) = %v, want %v", c.r, got, c.want)
		}
	}
}

func TestStartAndRememberFolder(t *testing.T) {
	var s Settings
	if s.RememberFolder(FolderImport, "", false) || s.RememberFolder("other", "/x", false) {
		t.Fatal("cancelled pick or unknown purpose must not change settings")
	}
	proj := filepath.Join("music", "tapes", "Mix")
	if !s.RememberFolder(FolderProject, proj, false) || s.LastProjectDir != filepath.Dir(proj) {
		t.Fatalf("project pick should remember its parent, got %q", s.LastProjectDir)
	}
	if s.RememberFolder(FolderProjectParent, filepath.Dir(proj), false) {
		t.Fatal("same folder again must report no change")
	}
	if !s.RememberFolder(FolderImport, filepath.Join("in", "a.mp3"), true) || s.LastImportDir != "in" {
		t.Fatalf("import file pick should remember its folder, got %q", s.LastImportDir)
	}
	if !s.RememberFolder(FolderImport, "albums", false) || s.StartFolder(FolderImport) != "albums" {
		t.Fatal("import folder pick should be remembered as is")
	}
	if s.StartFolder("other") != "" {
		t.Fatal("unknown purpose")
	}
}

func TestCalibrationDefaultsAndNormalize(t *testing.T) {
	d := Defaults()
	if d.ToneHz != 1000 || d.ToneDBFS != -10 || d.OutputTrimDB != 0 {
		t.Fatalf("defaults %+v", d)
	}
	s := Settings{ToneHz: 440, ToneDBFS: -6, OutputTrimDB: 12}.Normalize()
	if s.ToneHz != 1000 || s.ToneDBFS != -10 || s.OutputTrimDB != MaxOutputTrimDB {
		t.Fatalf("normalized %+v", s)
	}
	s = Settings{ToneHz: 10000, ToneDBFS: 0, OutputTrimDB: -30}.Normalize()
	if s.ToneHz != 10000 || s.ToneDBFS != 0 || s.OutputTrimDB != MinOutputTrimDB {
		t.Fatalf("kept %+v", s)
	}
}
