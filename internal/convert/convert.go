// Package convert decodes supported audio files and writes the project's
// track format: 44.1 kHz, 16-bit, stereo WAV, with bounded memory.
package convert

import (
	"context"
	"errors"
	"io"
	"math"
	"os"
	"time"

	"github.com/afrunt/digi2tape/internal/i18n"
	"github.com/afrunt/digi2tape/internal/loudness"
	"github.com/afrunt/digi2tape/internal/wav"
)

const (
	// Rate is the sample rate of every project track.
	Rate          = 44100
	chunkFrames   = 4096
	progressEvery = 250 * time.Millisecond
)

// Format is the WAV format Convert writes.
var Format = wav.Format{SampleRate: Rate, Channels: 2, BitDepth: 16}

// Range selects source frames [StartFrame, EndFrame); EndFrame <= 0 means to EOF.
type Range struct{ StartFrame, EndFrame int64 }

// Result describes the converted track.
type Result struct {
	DurationMs int64
	Loudness   loudness.Result
}

// maxDataBytes is a variable so tests can lower it.
var maxDataBytes = wav.MaxDataBytes

// Convert decodes src (optionally only r) and writes dst as 44.1 kHz/16-bit
// stereo. Progress receives source frames consumed and the expected total
// (zero when unknown). On error or cancellation dst is removed.
func Convert(ctx context.Context, src, dst string, r Range, progress func(done, total int64)) (res Result, err error) {
	in, err := os.Open(src)
	if err != nil {
		return Result{}, err
	}
	defer in.Close()
	dec, err := newDecoder(in)
	if err != nil {
		return Result{}, err
	}
	si := dec.Info()
	if si.Channels < 1 || si.Rate < 1000 {
		return Result{}, i18n.New("convert.noAudio")
	}
	if r.StartFrame < 0 || (r.EndFrame > 0 && r.EndFrame <= r.StartFrame) || (si.Frames > 0 && r.StartFrame >= si.Frames) {
		return Result{}, i18n.New("convert.badRange")
	}
	end := r.EndFrame
	if si.Frames > 0 && (end <= 0 || end > si.Frames) {
		end = si.Frames
	}
	var total int64
	if end > 0 {
		total = end - r.StartFrame
		if out := (total*Rate + int64(si.Rate)/2) / int64(si.Rate); uint64(out)*4 > maxDataBytes {
			return Result{}, i18n.New("convert.tooLarge")
		}
	}

	out, err := os.OpenFile(dst, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return Result{}, err
	}
	defer func() {
		if err != nil {
			out.Close()
			_ = os.Remove(dst)
		}
	}()
	w, err := wav.NewWriter(out, Format, wav.WithMaxDataBytes(maxDataBytes))
	if err != nil {
		return Result{}, err
	}

	exact := si.Rate == Rate && si.Bits <= 16 && !si.Float && si.Channels <= 2
	q := &quantizer{dither: !exact, meter: loudness.NewMeter(Rate, 2), w: w, seed: 0x9E3779B97F4A7C15}
	var sink frameSink = q
	var rs *resampler
	if si.Rate != Rate {
		rs = newResampler(si.Rate, Rate, q)
		sink = rs
	}

	pos := int64(0) // source frame index of the next decoded frame
	if r.StartFrame > 0 {
		if s, ok := dec.(seeker); ok {
			if got, serr := s.seek(r.StartFrame); serr == nil {
				pos = got
			}
		}
	}
	var (
		buf    = make([]float32, chunkFrames*si.Channels)
		stereo = make([]float64, 0, chunkFrames*2)
		last   = time.Now()
		done   int64
	)
	for {
		if err := ctx.Err(); err != nil {
			return Result{}, err
		}
		if end > 0 && pos >= end {
			break
		}
		n, derr := dec.Next(buf)
		frames := n / si.Channels
		if frames > 0 {
			lo, hi := int64(0), int64(frames)
			if pos < r.StartFrame {
				lo = min(hi, r.StartFrame-pos)
			}
			if end > 0 && pos+hi > end {
				hi = end - pos
			}
			if hi > lo {
				stereo = toStereo(stereo[:0], buf[int(lo)*si.Channels:int(hi)*si.Channels], si.Channels)
				if err := sink.push(stereo); err != nil {
					return Result{}, mapWriteErr(err)
				}
				done += hi - lo
			}
			pos += int64(frames)
			if progress != nil && time.Since(last) >= progressEvery {
				last = time.Now()
				progress(done, total)
			}
		}
		if derr == io.EOF {
			break
		}
		if derr != nil {
			return Result{}, i18n.New("convert.decode", derr)
		}
	}
	if done == 0 {
		if r.StartFrame > 0 {
			return Result{}, i18n.New("convert.badRange")
		}
		return Result{}, i18n.New("convert.noAudio")
	}
	if rs != nil {
		if err := rs.finish(done); err != nil {
			return Result{}, mapWriteErr(err)
		}
	}
	if err := q.flush(); err != nil {
		return Result{}, mapWriteErr(err)
	}
	if err := w.Close(); err != nil {
		return Result{}, err
	}
	if err := out.Close(); err != nil {
		return Result{}, err
	}
	if progress != nil {
		progress(done, max(total, done))
	}
	frames := int64(w.DataBytes() / 4)
	return Result{DurationMs: frames * 1000 / Rate, Loudness: q.meter.Result()}, nil
}

func mapWriteErr(err error) error {
	if errors.Is(err, wav.ErrSizeLimit) {
		return i18n.New("convert.tooLarge")
	}
	return err
}

// toStereo appends interleaved stereo frames: mono is duplicated, more than
// two channels are mixed down (even channels left, odd right).
func toStereo(dst []float64, in []float32, ch int) []float64 {
	for i := 0; i+ch <= len(in); i += ch {
		fr := in[i : i+ch]
		switch ch {
		case 1:
			dst = append(dst, float64(fr[0]), float64(fr[0]))
		case 2:
			dst = append(dst, float64(fr[0]), float64(fr[1]))
		default:
			var l, r, nl, nr float64
			for c, v := range fr {
				if c%2 == 0 {
					l += float64(v)
					nl++
				} else {
					r += float64(v)
					nr++
				}
			}
			dst = append(dst, l/nl, r/nr)
		}
	}
	return dst
}

type frameSink interface {
	push(stereo []float64) error
}

// quantizer turns float stereo frames into 16-bit PCM, with TPDF dither
// unless the input is known to be exact 16-bit values.
type quantizer struct {
	dither bool
	seed   uint64
	meter  *loudness.Meter
	w      *wav.Writer
	pcm    []byte
	fr     [2]float64
}

func (q *quantizer) rnd() float64 {
	q.seed ^= q.seed << 13
	q.seed ^= q.seed >> 7
	q.seed ^= q.seed << 17
	return float64(q.seed>>11) / (1 << 53)
}

func (q *quantizer) push(stereo []float64) error {
	for i := 0; i+1 < len(stereo); i += 2 {
		for c := 0; c < 2; c++ {
			v := stereo[i+c] * 32768
			if q.dither {
				v += q.rnd() - q.rnd()
			}
			x := int32(math.Round(v))
			x = max(-32768, min(32767, x))
			q.pcm = append(q.pcm, byte(x), byte(x>>8))
			q.fr[c] = float64(x) / 32768
		}
		q.meter.Frame(q.fr[:])
	}
	if len(q.pcm) >= chunkFrames*4 {
		return q.flush()
	}
	return nil
}

func (q *quantizer) flush() error {
	if len(q.pcm) == 0 {
		return nil
	}
	_, err := q.w.Write(q.pcm)
	q.pcm = q.pcm[:0]
	return err
}
