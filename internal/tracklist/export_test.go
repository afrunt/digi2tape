package tracklist

import "testing"

func tr(title, artist string, sec int64) Track {
	return Track{Title: title, Artist: artist, DurationMs: sec*1000 + 999}
}

func sample() []Cassette {
	return []Cassette{
		{Minutes: 90, Label: "Summer", A: []Track{tr("Mysterious", "Kid", 328), tr("To Be No. 1", "", 237)}, B: []Track{tr("Freshly Squeezed", "Duo", 238)}},
		{Minutes: 60},
		{Minutes: 46, A: []Track{tr("Last", "", 61)}},
	}
}

func TestRenderDefaultsMatchMixtapeLayout(t *testing.T) {
	o := Defaults()
	o.Labels = false
	want := `Tape 1
Length: 90
Duration: 00:13:23
Sides: 00:09:25/00:03:58

Side A
01. 5:28. Mysterious
02. 3:57. To Be No. 1

Side B
03. 3:58. Freshly Squeezed

Tape 3
Length: 46
Duration: 00:01:01
Sides: 00:01:01/00:00:00

Side A
04. 1:01. Last

Side B`
	if got := Render(sample(), o); got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestRenderOptions(t *testing.T) {
	o := Options{IncludeArtist: true, Numbering: NumberPerSide, Labels: true, TrackDurations: true, TrackNumbers: true}
	want := `Tape 1 — Summer
Side A
01. 5:28. Kid - Mysterious
02. 3:57. To Be No. 1

Side B
01. 3:58. Duo - Freshly Squeezed

Tape 3
Side A
01. 1:01. Last

Side B`
	if got := Render(sample(), o); got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestRenderWithoutTrackDurations(t *testing.T) {
	o := Defaults()
	o.TrackDurations = false
	o.Header = false
	want := `Tape 1 — Summer
Side A
01. Mysterious
02. To Be No. 1

Side B
03. Freshly Squeezed

Tape 3
Side A
04. Last

Side B`
	if got := Render(sample(), o); got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestRenderWithoutTrackNumbers(t *testing.T) {
	o := Defaults()
	o.TrackNumbers = false
	o.Header = false
	o.Labels = false
	want := `Tape 1
Side A
5:28. Mysterious
3:57. To Be No. 1

Side B
3:58. Freshly Squeezed

Tape 3
Side A
1:01. Last

Side B`
	if got := Render(sample(), o); got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	o.TrackDurations = false
	if got := Render(sample()[:1], o); got != "Tape 1\nSide A\nMysterious\nTo Be No. 1\n\nSide B\nFreshly Squeezed" {
		t.Fatalf("got:\n%s", got)
	}
}

func TestPadWidthGrowsWithCount(t *testing.T) {
	side := make([]Track, 100)
	got := Render([]Cassette{{Minutes: 110, A: side}}, Options{Numbering: "bogus", TrackDurations: true, TrackNumbers: true})
	if want := "100. 0:00. "; got[len(got)-len("\n\nSide B")-len(want):len(got)-len("\n\nSide B")] != want {
		t.Fatalf("unexpected tail: %q", got[len(got)-40:])
	}
	if Render([]Cassette{{Minutes: 60}}, Defaults()) != "" {
		t.Fatal("empty cassettes must render nothing")
	}
}
