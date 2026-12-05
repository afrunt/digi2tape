// Package jcard renders printable cassette inserts (J-cards) as one
// self-contained HTML document: inline CSS only, no scripts, no external
// resources, black ink on white.
package jcard

import (
	"fmt"
	"html"
	"strings"

	"github.com/afrunt/digi2tape/internal/tracklist"
)

// Panel sizes of an unfolded J-card in millimetres, left to right: back
// flap, spine, front.
const (
	HeightMM = 101.6
	FlapMM   = 15.0
	SpineMM  = 12.7
	FrontMM  = 65.0
)

// Options select what a card shows.
type Options struct {
	// Tracklist chooses numbering, durations and artist on the track lines.
	Tracklist tracklist.Options `json:"tracklist"`
	// TapeType prints the cassette type (C60…) on the spine.
	TapeType bool `json:"tapeType"`
}

// Cassette is one card. Title is the label or a "Cassette N" fallback.
type Cassette struct {
	Title string
	Type  string
	A, B  []tracklist.Track
}

// Text holds the localized words printed on the cards.
type Text struct {
	Lang  string
	SideA string
	SideB string
}

// fontSteps maps the track count of a card to the track-line size in points.
var fontSteps = []struct {
	upTo int
	pt   float64
}{{12, 8.5}, {20, 7.5}, {28, 6.5}, {36, 5.5}, {48, 4.8}}

const minPt = 4.2

// FontPt is the track-line size for a card with n tracks.
func FontPt(n int) float64 {
	for _, s := range fontSteps {
		if n <= s.upTo {
			return s.pt
		}
	}
	return minPt
}

// Render returns the document with one card per cassette that has tracks.
func Render(projectName string, cassettes []Cassette, o Options, tx Text) string {
	tl := make([]tracklist.Cassette, len(cassettes))
	for i, c := range cassettes {
		tl[i] = tracklist.Cassette{A: c.A, B: c.B}
	}
	entries := tracklist.Entries(tl, o.Tracklist)
	esc := html.EscapeString
	var b strings.Builder
	fmt.Fprintf(&b, "<!doctype html>\n<html lang=\"%s\">\n<head>\n<meta charset=\"utf-8\">\n<title>%s</title>\n<style>%s</style>\n</head>\n<body>\n<main>\n",
		esc(tx.Lang), esc(projectName+" J-card"), css())
	for i, c := range cassettes {
		if len(c.A) == 0 && len(c.B) == 0 {
			continue
		}
		sideA, sideB := tracklist.SideSeconds(c.A), tracklist.SideSeconds(c.B)
		fmt.Fprintf(&b, "<section class=\"card\">\n<div class=\"panel flap\"><div class=\"sum\">A %s</div><div class=\"sum\">B %s</div></div>\n",
			tracklist.MSS(sideA), tracklist.MSS(sideB))
		b.WriteString("<div class=\"panel spine\"><div class=\"spine-text\">")
		fmt.Fprintf(&b, "<b>%s</b> <span>%s</span>", esc(c.Title), esc(projectName))
		if o.TapeType && c.Type != "" {
			fmt.Fprintf(&b, " <span class=\"type\">%s</span>", esc(c.Type))
		}
		b.WriteString("</div></div>\n")
		fmt.Fprintf(&b, "<div class=\"panel front\" style=\"font-size:%.1fpt\">\n<h1>%s</h1>\n<h2>%s</h2>\n",
			FontPt(len(c.A)+len(c.B)), esc(c.Title), esc(projectName))
		for si, name := range []string{tx.SideA, tx.SideB} {
			es := entries[i][si]
			if len(es) == 0 {
				continue
			}
			fmt.Fprintf(&b, "<h3>%s</h3>\n<ol>\n", esc(name))
			for _, e := range es {
				b.WriteString("<li>")
				if e.Number != "" {
					fmt.Fprintf(&b, "<span class=\"n\">%s</span>", esc(e.Number))
				}
				fmt.Fprintf(&b, "<span class=\"t\">%s</span>", esc(e.Text))
				if e.Duration != "" {
					fmt.Fprintf(&b, "<span class=\"d\">%s</span>", esc(e.Duration))
				}
				b.WriteString("</li>\n")
			}
			b.WriteString("</ol>\n")
		}
		b.WriteString("</div>\n</section>\n")
	}
	b.WriteString("</main>\n</body>\n</html>\n")
	return b.String()
}

// css lays the cards two per row on A4 or Letter: dashed outer borders are
// cut lines, dashed inner borders are fold lines.
func css() string {
	return fmt.Sprintf(`
@page { margin: 10mm; }
* { box-sizing: border-box; }
html, body { margin: 0; background: #fff; color: #000; }
body { font-family: "Helvetica Neue", Helvetica, Arial, sans-serif; -webkit-print-color-adjust: exact; print-color-adjust: exact; }
main { display: flex; flex-wrap: wrap; gap: 4mm; padding: 4mm; }
@media print { main { padding: 0; } }
.card { display: flex; height: %[1]gmm; border: 0.2mm dashed #777; break-inside: avoid; page-break-inside: avoid; }
.panel { height: 100%%; overflow: hidden; padding: 2mm; }
.flap { width: %[2]gmm; border-right: 0.2mm dashed #aaa; font-size: 6pt; display: flex; flex-direction: column; justify-content: flex-end; }
.spine { width: %[3]gmm; border-right: 0.2mm dashed #aaa; padding: 1mm; display: flex; align-items: center; justify-content: center; }
.spine-text { writing-mode: vertical-rl; transform: rotate(180deg); white-space: nowrap; overflow: hidden; max-height: 100%%; font-size: 7pt; }
.spine-text span { margin-left: 2mm; }
.type { font-weight: bold; }
.front { width: %[4]gmm; line-height: 1.25; }
h1 { font-size: 11pt; margin: 0 0 0.5mm; overflow-wrap: anywhere; }
h2 { font-size: 7pt; font-weight: normal; margin: 0 0 1.5mm; overflow-wrap: anywhere; }
h3 { font-size: 1em; margin: 1.5mm 0 0.5mm; text-transform: uppercase; letter-spacing: 0.05em; }
ol { list-style: none; margin: 0; padding: 0; }
li { display: flex; gap: 1mm; }
.n { font-variant-numeric: tabular-nums; }
.t { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.d { font-variant-numeric: tabular-nums; }
`, HeightMM, FlapMM, SpineMM, FrontMM)
}
