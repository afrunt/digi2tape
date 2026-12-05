package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/afrunt/digi2tape/internal/i18n"
	"github.com/afrunt/digi2tape/internal/jcard"
	"github.com/afrunt/digi2tape/internal/project"
)

func TestOpenFileOnlySavedPaths(t *testing.T) {
	a := &App{}
	var opened []string
	a.openFn = func(p string) error { opened = append(opened, p); return nil }
	path := filepath.Join(t.TempDir(), "x.html")
	if err := a.OpenFile(path); i18n.KeyOf(err) != "app.openRefused" {
		t.Fatalf("unsaved path: %v", err)
	}
	if err := a.writeSaved(path, []byte("<p>")); err != nil {
		t.Fatal(err)
	}
	if err := a.OpenFile(path + "/../x.html"); err != nil {
		t.Fatal(err)
	}
	if len(opened) != 1 {
		t.Fatalf("opened %v", opened)
	}
}

func TestJCardHTMLUsesPlayLengthAndFallbackTitle(t *testing.T) {
	a, cid, id := previewApp(t)
	a.player.Stop()
	long := addTrack(t, a.proj, "Long", 44100*3, func(int, int) int32 { return 0 })
	for _, tid := range []string{id, long} {
		if _, err := a.MoveTrack(tid, project.Location{CassetteID: cid, Side: "A", Index: -1}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := a.SetTrackTrim(long, project.Trim{TrimEndMs: 1000}); err != nil {
		t.Fatal(err)
	}
	out, err := a.JCardHTML(jcard.Options{TapeType: true})
	if err != nil {
		t.Fatal(err)
	}
	// 1 s + 2 s trimmed play length.
	for _, want := range []string{i18n.T("jcard.cassette", 1), "A 0:03", `<span class="type">C60</span>`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q", want)
		}
	}
	if !a.settings.Load().JCardTapeType {
		t.Fatal("option not remembered")
	}
}
