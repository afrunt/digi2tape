package scan

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/afrunt/digi2tape/internal/testaudio"
)

func write(t *testing.T, p, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestNatural(t *testing.T) {
	cases := [][2]string{{"2 a", "10 a"}, {"a2", "a10"}, {"A", "b"}, {"track", "track1"}, {"01", "2"}}
	for _, c := range cases {
		if !Natural(c[0], c[1]) || Natural(c[1], c[0]) {
			t.Errorf("Natural(%q,%q) wrong", c[0], c[1])
		}
	}
}

func TestScanFolder(t *testing.T) {
	dir := t.TempDir()
	sine := testaudio.Sine(44100, 440, 0.3)
	for _, d := range []string{"a", "b", "c"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// Tag numbers override name order within a folder.
	if err := testaudio.WriteFLAC(filepath.Join(dir, "a", "z.flac"), 44100, 44100, [][2]string{{"TITLE", "First"}, {"TRACKNUMBER", "1/2"}}, sine); err != nil {
		t.Fatal(err)
	}
	if err := testaudio.WriteFLAC(filepath.Join(dir, "a", "b.flac"), 44100, 22050, [][2]string{{"TITLE", "Second"}, {"TRACKNUMBER", "2"}}, sine); err != nil {
		t.Fatal(err)
	}
	// Untagged files sort naturally and use the file name.
	for _, n := range []string{"10 ten.wav", "2 two.wav"} {
		if err := testaudio.WriteWAV(filepath.Join(dir, "b", n), 48000, 2, 4800, sine); err != nil {
			t.Fatal(err)
		}
	}
	// Image referenced by a cue is listed only through the sheet.
	if err := testaudio.WriteWAV(filepath.Join(dir, "c", "img.wav"), 44100, 2, 44100*3, sine); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "c", "img.cue"), "TITLE \"Album\"\nFILE \"img.wav\" WAVE\n  TRACK 01 AUDIO\n    TITLE \"One\"\n    INDEX 01 00:00:00\n  TRACK 02 AUDIO\n    TITLE \"Two\"\n    INDEX 01 00:01:00\n")
	write(t, filepath.Join(dir, ".hidden", "x.wav"), "junk")
	write(t, filepath.Join(dir, "d", "broken.mp3"), "not audio")
	write(t, filepath.Join(dir, "d", "notes.txt"), "skip")

	cs, err := Scan(context.Background(), []string{dir})
	if err != nil {
		t.Fatal(err)
	}
	var titles []string
	for _, c := range cs {
		titles = append(titles, c.Title)
	}
	want := []string{"First", "Second", "2 two", "10 ten", "One", "Two", "broken"}
	if len(titles) != len(want) {
		t.Fatalf("titles %q, want %q", titles, want)
	}
	for i := range want {
		if titles[i] != want[i] {
			t.Fatalf("titles %q, want %q", titles, want)
		}
	}
	if cs[0].DurationMs != 1000 || cs[2].DurationMs != 100 {
		t.Errorf("durations %d %d", cs[0].DurationMs, cs[2].DurationMs)
	}
	one, two := cs[4], cs[5]
	if one.Range.StartFrame != 0 || one.Range.EndFrame != 44100 || one.DurationMs != 1000 || one.Album != "Album" {
		t.Errorf("cue track 1 %+v", one)
	}
	if two.Range.StartFrame != 44100 || two.Range.EndFrame != 0 || two.DurationMs != 2000 || two.CueTrack != 2 {
		t.Errorf("cue track 2 %+v", two)
	}
	if cs[6].Error == "" {
		t.Error("broken file has no error")
	}
}

func TestScanMissingCueFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "x.cue")
	write(t, p, "FILE \"gone.flac\" WAVE\n  TRACK 01 AUDIO\n    INDEX 01 00:00:00\n")
	cs, err := Scan(context.Background(), []string{p})
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 1 || cs[0].Error == "" {
		t.Fatalf("%+v", cs)
	}
}

func TestScanPlaylistKeepsOrder(t *testing.T) {
	dir := t.TempDir()
	sine := testaudio.Sine(44100, 440, 0.3)
	if err := os.MkdirAll(filepath.Join(dir, "m"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"a.wav", "b.wav", "c.wav"} {
		if err := testaudio.WriteWAV(filepath.Join(dir, "m", n), 44100, 2, 4410, sine); err != nil {
			t.Fatal(err)
		}
	}
	pl := filepath.Join(dir, "mix.m3u")
	write(t, pl, "#EXTM3U\nm/c.wav\nm/a.wav\nm/gone.wav\nhttp://x/y\nm/b.wav\n")
	cs, err := Scan(context.Background(), []string{pl})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range cs {
		got = append(got, c.Title)
		if c.Playlist != pl {
			t.Errorf("%s: playlist %q", c.Title, c.Playlist)
		}
	}
	want := []string{"c", "a", "gone", "b", "mix"}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v want %v", got, want)
		}
	}
	if cs[2].Error == "" || cs[4].Error == "" || cs[0].Error != "" {
		t.Fatalf("errors: %+v", cs)
	}
}

func TestScanFolderIgnoresPlaylists(t *testing.T) {
	dir := t.TempDir()
	sine := testaudio.Sine(44100, 440, 0.3)
	if err := testaudio.WriteWAV(filepath.Join(dir, "a.wav"), 44100, 2, 4410, sine); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "all.m3u"), "a.wav\n")
	cs, err := Scan(context.Background(), []string{dir})
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 1 || cs[0].Playlist != "" || !cs[0].Folder {
		t.Fatalf("got %+v", cs)
	}
}
