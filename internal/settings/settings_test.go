package settings

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/afrunt/digi2tape/internal/appdata"
	"github.com/afrunt/digi2tape/internal/tape"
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
	in := Settings{OutputDeviceName: "USB Audio", MonitorDeviceName: "Headphones", PreviewDeviceName: "Speakers", Language: "uk", Theme: "light", FontScale: 120, DefaultTape: tape.C60, LastImportDir: "/m", CountdownOn: true, CountdownSec: 12, UnassignedCollapsed: true}
	if err := st.Save(in); err != nil {
		t.Fatal(err)
	}
	if got := st.Load(); !reflect.DeepEqual(got, in) {
		t.Fatalf("got %+v", got)
	}
	_ = st.Save(Settings{Language: "fr", Theme: "blue", FontScale: 300, DefaultTape: "C120", CountdownSec: 31})
	if got := st.Load(); got.Language != "en" || got.Theme != "dark" || got.FontScale != 150 || got.DefaultTape != tape.C90 || got.CountdownSec != DefaultCountdownSec {
		t.Fatalf("not normalized: %+v", got)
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
