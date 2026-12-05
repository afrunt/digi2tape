package playlist

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestParseM3U(t *testing.T) {
	dir := filepath.FromSlash("/music/list")
	data := "\xEF\xBB\xBF#EXTM3U\n#EXTINF:123,Artist - One\nsub/one.mp3\n\n/abs/two.flac\nhttp://radio.example/stream\nfile:///abs/three%20x.wav\nsub/one.mp3\n"
	l := Parse([]byte(data), dir, false)
	want := []string{filepath.Join(dir, "sub", "one.mp3"), filepath.FromSlash("/abs/two.flac"), filepath.FromSlash("/abs/three x.wav")}
	if !reflect.DeepEqual(l.Paths, want) || l.Skipped != 1 {
		t.Fatalf("got %v skipped %d", l.Paths, l.Skipped)
	}
}

func TestParsePLSOrder(t *testing.T) {
	data := "[playlist]\nFile2=b.mp3\nTitle2=B\nFile1=a.mp3\nfile10=c.mp3\nNumberOfEntries=3\n"
	l := Parse([]byte(data), "/d", true)
	want := []string{filepath.Join("/d", "a.mp3"), filepath.Join("/d", "b.mp3"), filepath.Join("/d", "c.mp3")}
	if !reflect.DeepEqual(l.Paths, want) {
		t.Fatalf("got %v", l.Paths)
	}
}

func TestParseLatin1(t *testing.T) {
	l := Parse([]byte("caf\xe9.mp3\n"), "/d", false)
	if len(l.Paths) != 1 || filepath.Base(l.Paths[0]) != "café.mp3" {
		t.Fatalf("got %v", l.Paths)
	}
}

func TestIs(t *testing.T) {
	for _, p := range []string{"a.m3u", "b.M3U8", "c.pls"} {
		if !Is(p) {
			t.Errorf("%s", p)
		}
	}
	if Is("d.mp3") {
		t.Error("mp3")
	}
}
