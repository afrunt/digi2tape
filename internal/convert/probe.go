package convert

import (
	"bufio"
	"os"
	"strconv"
	"strings"

	"github.com/bogem/id3v2/v2"
	"github.com/mewkiz/flac"
	"github.com/mewkiz/flac/meta"
)

// Tags are the descriptive fields read from a file.
type Tags struct {
	Title, Artist, Album string
	TrackNo              int
}

// Info describes a source file without decoding its audio.
type Info struct {
	Rate     int
	Channels int
	Frames   int64 // 0 when unknown
	Tags     Tags
}

// DurationMs is the length of frames at the source rate.
func (i Info) DurationMs(frames int64) int64 {
	if i.Rate <= 0 {
		return 0
	}
	return frames * 1000 / int64(i.Rate)
}

// Probe reads a file's format, length and tags.
func Probe(path string) (Info, error) {
	f, err := os.Open(path)
	if err != nil {
		return Info{}, err
	}
	defer f.Close()
	dec, err := newDecoder(f)
	if err != nil {
		return Info{}, err
	}
	si := dec.Info()
	out := Info{Rate: si.Rate, Channels: si.Channels, Frames: max(si.Frames, 0)}
	switch d := dec.(type) {
	case *flacDecoder:
		out.Tags = flacTags(path)
	case *vorbisDecoder:
		out.Tags = vorbisTags(d.r.CommentHeader().Comments)
	case *mp3Decoder:
		out.Tags = id3Tags(path)
	}
	return out, nil
}

func trackNo(s string) int {
	if i := strings.IndexByte(s, '/'); i >= 0 {
		s = s[:i]
	}
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}

func commentTags(pairs [][2]string) Tags {
	var t Tags
	for _, p := range pairs {
		v := strings.TrimSpace(p[1])
		switch strings.ToUpper(p[0]) {
		case "TITLE":
			t.Title = v
		case "ARTIST":
			t.Artist = v
		case "ALBUM":
			t.Album = v
		case "TRACKNUMBER":
			t.TrackNo = trackNo(v)
		}
	}
	return t
}

func vorbisTags(comments []string) Tags {
	pairs := make([][2]string, 0, len(comments))
	for _, c := range comments {
		if k, v, ok := strings.Cut(c, "="); ok {
			pairs = append(pairs, [2]string{k, v})
		}
	}
	return commentTags(pairs)
}

func flacTags(path string) Tags {
	f, err := os.Open(path)
	if err != nil {
		return Tags{}
	}
	defer f.Close()
	s, err := flac.Parse(bufio.NewReader(f))
	if err != nil {
		return Tags{}
	}
	for _, b := range s.Blocks {
		if vc, ok := b.Body.(*meta.VorbisComment); ok {
			return commentTags(vc.Tags)
		}
	}
	return Tags{}
}

func id3Tags(path string) Tags {
	tag, err := id3v2.Open(path, id3v2.Options{Parse: true, ParseFrames: []string{"Title", "Artist", "Album", "TRCK"}})
	if err != nil {
		return Tags{}
	}
	defer tag.Close()
	return Tags{Title: strings.TrimSpace(tag.Title()), Artist: strings.TrimSpace(tag.Artist()), Album: strings.TrimSpace(tag.Album()),
		TrackNo: trackNo(tag.GetTextFrame("TRCK").Text)}
}
