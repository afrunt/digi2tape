package cue

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/afrunt/digi2tape/internal/i18n"
	"github.com/afrunt/digi2tape/internal/testaudio"
	"golang.org/x/text/encoding/charmap"
)

const album = `REM GENRE Rock
PERFORMER "Кино"
TITLE "Группа крови"
FILE "album.flac" WAVE
  TRACK 01 AUDIO
    TITLE "Группа крови"
    INDEX 01 00:00:00
  TRACK 02 AUDIO
    TITLE "Закрой за мной дверь"
    PERFORMER Other
    INDEX 00 04:40:00
    INDEX 01 04:42:37
`

func TestParseUTF8WithBOMAndCRLF(t *testing.T) {
	data := []byte("\xEF\xBB\xBF" + album)
	sh, err := Parse([]byte(string(data)))
	if err != nil {
		t.Fatal(err)
	}
	if sh.Title != "Группа крови" || sh.Performer != "Кино" || len(sh.Tracks) != 2 {
		t.Fatalf("%+v", sh)
	}
	t2 := sh.Tracks[1]
	if t2.Number != 2 || t2.Title != "Закрой за мной дверь" || t2.Performer != "Other" || sh.Tracks[0].Performer != "Кино" {
		t.Fatalf("%+v", t2)
	}
	// The pregap (INDEX 00) is ignored; 04:42:37 = 282 s + 37/75 s.
	if got, want := t2.StartFrame(44100), int64(282*44100+37*44100/75); got != want {
		t.Fatalf("start %d want %d", got, want)
	}
	crlf := []byte{}
	for _, b := range []byte(album) {
		if b == '\n' {
			crlf = append(crlf, '\r')
		}
		crlf = append(crlf, b)
	}
	if sh2, err := Parse(crlf); err != nil || sh2.Tracks[1].Title != t2.Title {
		t.Fatalf("CRLF: %v", err)
	}
}

func TestParseCP1251(t *testing.T) {
	enc, err := charmap.Windows1251.NewEncoder().String(album)
	if err != nil {
		t.Fatal(err)
	}
	sh, err := Parse([]byte(enc))
	if err != nil {
		t.Fatal(err)
	}
	if sh.Performer != "Кино" || sh.Tracks[1].Title != "Закрой за мной дверь" {
		t.Fatalf("decoding failed: %q", sh.Performer)
	}
}

func TestParseErrors(t *testing.T) {
	cases := map[string]string{
		"cue.noIndex":         "FILE a.wav WAVE\nTRACK 01 AUDIO\nTITLE x\n",
		"cue.noTracks":        "TITLE x\n",
		"cue.trackBeforeFile": "TRACK 01 AUDIO\nINDEX 01 00:00:00\n",
		"cue.badTime":         "FILE a.wav WAVE\nTRACK 01 AUDIO\nINDEX 01 00:61:00\n",
		"cue.order":           "FILE a.wav WAVE\nTRACK 01 AUDIO\nINDEX 01 01:00:00\nTRACK 02 AUDIO\nINDEX 01 00:30:00\n",
	}
	for key, text := range cases {
		_, err := Parse([]byte(text))
		if i18n.KeyOf(err) != key {
			t.Errorf("%s: got %v", key, err)
		}
	}
}

func TestResolveMultiFileAndRenamedExtension(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "one.flac"), []byte("x"), 0o644) // sheet says one.wav
	text := "FILE \"one.wav\" WAVE\nTRACK 01 AUDIO\nINDEX 01 00:00:00\nFILE \"two.wav\" WAVE\nTRACK 02 AUDIO\nINDEX 01 00:00:00\n"
	path := filepath.Join(dir, "a.cue")
	_ = os.WriteFile(path, []byte(text), 0o644)
	sh, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !sh.Tracks[0].Available || sh.Tracks[0].File != filepath.Join(dir, "one.flac") {
		t.Fatalf("renamed extension not found: %+v", sh.Tracks[0])
	}
	if sh.Tracks[1].Available {
		t.Fatal("missing file marked available")
	}
}

func TestEmbeddedVorbisComment(t *testing.T) {
	path := filepath.Join(t.TempDir(), "album.flac")
	if err := testaudio.WriteFLAC(path, 44100, 10000, [][2]string{{"CUESHEET", album}}, testaudio.Sine(44100, 440, 0.5)); err != nil {
		t.Fatal(err)
	}
	sh, err := Embedded(path)
	if err != nil || sh == nil {
		t.Fatalf("embedded: %v", err)
	}
	if len(sh.Tracks) != 2 || sh.Tracks[1].File != path || !sh.Tracks[1].Available || sh.Tracks[1].Title == "" {
		t.Fatalf("%+v", sh.Tracks)
	}
	plain := filepath.Join(t.TempDir(), "plain.flac")
	_ = testaudio.WriteFLAC(plain, 44100, 1000, nil, testaudio.Sine(44100, 440, 0.5))
	if sh, err := Embedded(plain); err != nil || sh != nil {
		t.Fatalf("plain FLAC: %v %v", sh, err)
	}
}
