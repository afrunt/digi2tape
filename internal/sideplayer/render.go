// Package sideplayer renders a cassette side as one continuous programme and
// plays it to the deck output, optionally mirrored to a monitor output.
package sideplayer

import (
	"io"
	"math"
	"os"

	"github.com/afrunt/digi2tape/internal/audio"
	"github.com/afrunt/digi2tape/internal/i18n"
	"github.com/afrunt/digi2tape/internal/wav"
)

// Format is the project audio format and the output format.
var Format = audio.Format{SampleRate: 44100, Channels: 2, BitDepth: 16}

const frameBytes = 4

// MsToFrames converts milliseconds to frames at the project rate.
func MsToFrames(ms int64) int64 { return ms * int64(Format.SampleRate) / 1000 }

// FramesToMs converts frames at the project rate to milliseconds.
func FramesToMs(f int64) int64 { return f * 1000 / int64(Format.SampleRate) }

// Item is one track of a side.
type Item struct {
	ID     string
	Path   string
	GainDB float64
	// The trim skips the ends of the file; the fades ramp the trimmed range
	// linearly from and to silence.
	TrimStartMs, TrimEndMs int64
	FadeInMs, FadeOutMs    int64
}

type segment struct {
	Item
	gain    float64 // linear
	dataOff int64   // byte offset of the first played frame
	frames  int64   // played frames
	fadeIn  int64
	fadeOut int64
	start   int64 // programme position of the first frame
}

// factor is the fade gain of frame k of the segment.
func (s segment) factor(k int64) float64 {
	g := 1.0
	if k < s.fadeIn {
		g = float64(k) / float64(s.fadeIn)
	}
	if left := s.frames - 1 - k; left < s.fadeOut {
		g = min(g, float64(left)/float64(s.fadeOut))
	}
	return g
}

// Renderer describes a side programme: lead-in silence, then the tracks with
// gap silence between them.
type Renderer struct {
	segs  []segment
	total int64
}

// NewRenderer reads the track headers. Every file must exist and be in the
// project format.
func NewRenderer(items []Item, leadInMs, gapMs int64) (*Renderer, error) {
	r := &Renderer{}
	pos := MsToFrames(leadInMs)
	gap := MsToFrames(gapMs)
	missing := 0
	for i, it := range items {
		f, err := os.Open(it.Path)
		if err != nil {
			missing++
			continue
		}
		st, err := f.Stat()
		if err != nil {
			f.Close()
			return nil, err
		}
		fm, off, n, err := wav.ReadHeader(f, st.Size())
		f.Close()
		if err != nil {
			return nil, err
		}
		if fm != Format {
			return nil, i18n.New("convert.unsupported")
		}
		skip := min(MsToFrames(max(it.TrimStartMs, 0)), n/frameBytes)
		frames := max(n/frameBytes-skip-MsToFrames(max(it.TrimEndMs, 0)), 0)
		seg := segment{Item: it, gain: math.Pow(10, it.GainDB/20), dataOff: off + skip*frameBytes, frames: frames, start: pos,
			fadeIn: min(MsToFrames(max(it.FadeInMs, 0)), frames), fadeOut: min(MsToFrames(max(it.FadeOutMs, 0)), frames)}
		r.segs = append(r.segs, seg)
		pos += seg.frames
		if i < len(items)-1 {
			pos += gap
		}
	}
	if missing > 0 {
		return nil, i18n.New("side.missing", missing)
	}
	if len(r.segs) > 0 {
		r.total = pos
	}
	return r, nil
}

// Total is the programme length in frames.
func (r *Renderer) Total() int64 { return r.total }

// Position describes where a programme position falls.
type Position struct {
	// Index is the track playing or, in a gap, the track that just ended; -1
	// in the lead-in.
	Index int `json:"index"`
	// InTrack is false in the lead-in and in gaps.
	InTrack bool `json:"inTrack"`
	// OffsetMs is the position within the track.
	OffsetMs int64 `json:"offsetMs"`
	// TrackLeftMs is what remains of the track.
	TrackLeftMs int64 `json:"trackLeftMs"`
	// LeftMs is what remains of the programme.
	LeftMs int64 `json:"leftMs"`
}

// Locate maps a programme position in frames.
func (r *Renderer) Locate(pos int64) Position {
	p := Position{Index: -1, LeftMs: FramesToMs(max(r.total-pos, 0))}
	for i, s := range r.segs {
		if pos < s.start {
			break
		}
		p.Index = i
		if pos < s.start+s.frames {
			p.InTrack = true
			p.OffsetMs = FramesToMs(pos - s.start)
			p.TrackLeftMs = FramesToMs(s.start + s.frames - pos)
		}
	}
	return p
}

// TrackStart is the programme position of track i in frames.
func (r *Renderer) TrackStart(i int) int64 {
	if i < 0 || i >= len(r.segs) {
		return 0
	}
	return r.segs[i].start
}

// Reader produces the programme PCM sequentially from a position.
type Reader struct {
	r    *Renderer
	pos  int64
	cur  int
	f    *os.File
	buf  []byte
	seed uint64
}

// Open returns a reader starting at pos frames.
func (r *Renderer) Open(pos int64) *Reader {
	return &Reader{r: r, pos: min(max(pos, 0), r.total), cur: -1, seed: 0x9E3779B97F4A7C15}
}

// Close releases the open track file.
func (rd *Reader) Close() error {
	if rd.f != nil {
		err := rd.f.Close()
		rd.f = nil
		return err
	}
	return nil
}

// Read fills p (whole frames) with programme audio; io.EOF after the end.
func (rd *Reader) Read(p []byte) (int, error) {
	p = p[:len(p)-len(p)%frameBytes]
	n := 0
	for n < len(p) && rd.pos < rd.r.total {
		want := int64(len(p)-n) / frameBytes
		idx := -1
		for i, s := range rd.r.segs {
			if rd.pos < s.start {
				want = min(want, s.start-rd.pos) // silence up to the next track
				break
			}
			if rd.pos < s.start+s.frames {
				idx = i
				want = min(want, s.start+s.frames-rd.pos)
				break
			}
		}
		if idx < 0 {
			want = min(want, rd.r.total-rd.pos)
			clear(p[n : n+int(want)*frameBytes])
		} else {
			if err := rd.read(idx, p[n:n+int(want)*frameBytes]); err != nil {
				return n, err
			}
		}
		n += int(want) * frameBytes
		rd.pos += want
	}
	if n == 0 && rd.pos >= rd.r.total {
		return 0, io.EOF
	}
	return n, nil
}

func (rd *Reader) read(idx int, out []byte) error {
	s := rd.r.segs[idx]
	if rd.cur != idx {
		rd.Close()
		f, err := os.Open(s.Path)
		if err != nil {
			return err
		}
		rd.f, rd.cur = f, idx
	}
	k := rd.pos - s.start
	off := s.dataOff + k*frameBytes
	if _, err := rd.f.ReadAt(out, off); err != nil && err != io.EOF {
		return err
	}
	n := int64(len(out) / frameBytes)
	if k >= s.fadeIn && k+n <= s.frames-s.fadeOut {
		if s.GainDB != 0 {
			rd.applyGain(out, s.gain)
		}
		return nil
	}
	for j := int64(0); j < n; j++ {
		g := s.gain * s.factor(k+j)
		if g != 1 {
			rd.applyGain(out[j*frameBytes:(j+1)*frameBytes], g)
		}
	}
	return nil
}

// rand returns a uniform value in [-0.5, 0.5).
func (rd *Reader) rand() float64 {
	rd.seed ^= rd.seed << 13
	rd.seed ^= rd.seed >> 7
	rd.seed ^= rd.seed << 17
	return float64(rd.seed>>11)/float64(1<<53) - 0.5
}

// applyGain scales 16-bit samples with TPDF dither and clamps.
func (rd *Reader) applyGain(b []byte, g float64) {
	for i := 0; i+1 < len(b); i += 2 {
		v := float64(int16(uint16(b[i])|uint16(b[i+1])<<8))*g + rd.rand() + rd.rand()
		s := int64(math.Round(v))
		s = min(max(s, math.MinInt16), math.MaxInt16)
		b[i], b[i+1] = byte(s), byte(s>>8)
	}
}

// toneReader is an endless sine on both channels.
type toneReader struct {
	i   int64
	hz  float64
	amp float64
}

// DefaultToneHz and DefaultToneDBFS describe the default calibration tone.
const (
	DefaultToneHz   = 1000
	DefaultToneDBFS = -10
)

// newTone returns a sine of hz at dbfs; levels above 0 dBFS clip.
func newTone(hz, dbfs float64) *toneReader {
	return &toneReader{hz: hz, amp: math.Pow(10, dbfs/20) * math.MaxInt16}
}

func (t *toneReader) Read(p []byte) (int, error) {
	n := len(p) - len(p)%frameBytes
	for o := 0; o < n; o += frameBytes {
		v := math.Round(t.amp * math.Sin(2*math.Pi*t.hz*float64(t.i)/float64(Format.SampleRate)))
		s := int16(min(max(v, math.MinInt16), math.MaxInt16))
		p[o], p[o+1], p[o+2], p[o+3] = byte(s), byte(uint16(s)>>8), byte(s), byte(uint16(s)>>8)
		t.i++
	}
	return n, nil
}

func (t *toneReader) Close() error { return nil }
