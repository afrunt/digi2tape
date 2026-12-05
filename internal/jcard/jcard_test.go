package jcard

import (
	"strings"
	"testing"

	"github.com/afrunt/digi2tape/internal/tracklist"
)

var tx = Text{Lang: "en", SideA: "Side A", SideB: "Side B"}

func cards() []Cassette {
	return []Cassette{
		{Title: "Road <Trip> & \"Co\"", Type: "C60", A: []tracklist.Track{{Title: "One", Artist: "A&B", DurationMs: 61_000}}, B: []tracklist.Track{{Title: "Two", DurationMs: 30_500}}},
		{Title: "Empty", Type: "C90"},
		{Title: "Cassette 3", Type: "C90", A: []tracklist.Track{{Title: "Three", DurationMs: 1000}}},
	}
}

func TestRenderEscapesAndIsSelfContained(t *testing.T) {
	out := Render("Mix <script>alert(1)</script>", cards(), Options{Tracklist: tracklist.Options{IncludeArtist: true}}, tx)
	for _, bad := range []string{"<script", "<Trip>", "A&B", "http://", "https://", "<link", "<img", "@import"} {
		if strings.Contains(out, bad) {
			t.Errorf("output contains %q", bad)
		}
	}
	for _, want := range []string{"Road &lt;Trip&gt; &amp; &#34;Co&#34;", "A&amp;B - One", "Mix &lt;script&gt;"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestRenderOneCardPerCassetteWithTracks(t *testing.T) {
	out := Render("Mix", cards(), Options{}, tx)
	if n := strings.Count(out, `<section class="card">`); n != 2 {
		t.Fatalf("%d cards", n)
	}
	if strings.Contains(out, ">Empty<") {
		t.Fatal("empty cassette rendered")
	}
	if !strings.Contains(out, "A 1:01") || !strings.Contains(out, "B 0:30") {
		t.Fatal("side totals missing")
	}
	if strings.Count(out, "<h3>Side B</h3>") != 1 {
		t.Fatal("empty side B heading printed")
	}
}

func TestRenderOptions(t *testing.T) {
	plain := Render("Mix", cards(), Options{}, tx)
	if strings.Contains(plain, `class="n"`) || strings.Contains(plain, `class="d"`) || strings.Contains(plain, `class="type"`) || strings.Contains(plain, "A&amp;B") {
		t.Fatal("options off but parts printed")
	}
	full := Render("Mix", cards(), Options{TapeType: true, Tracklist: tracklist.Options{TrackNumbers: true, TrackDurations: true, Numbering: tracklist.NumberContinuous}}, tx)
	for _, want := range []string{`<span class="type">C60</span>`, `<span class="n">03</span><span class="t">Three</span><span class="d">0:01</span>`} {
		if !strings.Contains(full, want) {
			t.Errorf("missing %q", want)
		}
	}
	perSide := Render("Mix", cards(), Options{Tracklist: tracklist.Options{TrackNumbers: true, Numbering: tracklist.NumberPerSide}}, tx)
	if !strings.Contains(perSide, `<span class="n">01</span><span class="t">Two</span>`) {
		t.Fatal("per-side numbering not restarted")
	}
}

func TestFontShrinksWithTrackCount(t *testing.T) {
	prev := FontPt(1)
	for _, n := range []int{13, 21, 29, 37, 49} {
		if pt := FontPt(n); pt >= prev {
			t.Fatalf("%d tracks: %v not below %v", n, pt, prev)
		} else {
			prev = pt
		}
	}
}
