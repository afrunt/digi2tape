package convert

import (
	"bufio"
	"io"
	"os"

	"github.com/hajimehoshi/go-mp3"
	"github.com/jfreymuth/oggvorbis"
	"github.com/mewkiz/flac"

	"github.com/afrunt/digi2tape/internal/i18n"
)

// ErrUnsupported marks a file that is not a supported audio format.
var ErrUnsupported = i18n.New("convert.unsupported")

type info struct {
	Rate, Channels, Bits int
	Float                bool
	Frames               int64 // -1 when unknown
}

type decoder interface {
	Info() info
	// Next fills dst with interleaved samples in [-1,1] and returns how many
	// values were written (a multiple of the channel count), or io.EOF.
	Next(dst []float32) (int, error)
}

// seeker is implemented by decoders that can jump close to a frame; seek
// returns the frame actually reached, which is at or before the request.
type seeker interface {
	seek(frame int64) (int64, error)
}

func newDecoder(f *os.File) (decoder, error) {
	head := make([]byte, 64)
	n, _ := f.ReadAt(head, 0)
	head = head[:n]
	if len(head) < 4 {
		return nil, ErrUnsupported
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	switch {
	case string(head[0:4]) == "RIFF":
		return newWAVDecoder(f)
	case string(head[0:4]) == "fLaC", hasID3(head) && afterID3(f, head) == "fLaC":
		return newFLACDecoder(f)
	case string(head[0:4]) == "OggS":
		if len(head) >= 36 && string(head[28:36]) == "OpusHead" {
			return nil, i18n.New("convert.opus")
		}
		return newVorbisDecoder(f)
	case hasID3(head), head[0] == 0xFF && head[1]&0xE0 == 0xE0:
		return newMP3Decoder(f)
	}
	return nil, ErrUnsupported
}

func hasID3(b []byte) bool { return len(b) >= 10 && string(b[0:3]) == "ID3" }

func afterID3(f *os.File, head []byte) string {
	size := int64(head[6]&0x7F)<<21 | int64(head[7]&0x7F)<<14 | int64(head[8]&0x7F)<<7 | int64(head[9]&0x7F)
	var b [4]byte
	if _, err := f.ReadAt(b[:], 10+size); err != nil {
		return ""
	}
	return string(b[:])
}

type mp3Decoder struct {
	d   *mp3.Decoder
	raw []byte
}

func newMP3Decoder(f *os.File) (decoder, error) {
	d, err := mp3.NewDecoder(f)
	if err != nil {
		return nil, i18n.New("convert.badMp3", err)
	}
	return &mp3Decoder{d: d}, nil
}

func (m *mp3Decoder) Info() info {
	// The decoder always yields 16-bit stereo.
	return info{Rate: m.d.SampleRate(), Channels: 2, Bits: 16, Frames: m.d.Length() / 4}
}

func (m *mp3Decoder) Next(dst []float32) (int, error) {
	n := len(dst) / 2 * 2
	if cap(m.raw) < n*2 {
		m.raw = make([]byte, n*2)
	}
	b := m.raw[:n*2]
	got, err := io.ReadFull(m.d, b)
	got -= got % 4
	for i := 0; i < got/2; i++ {
		dst[i] = float32(int16(uint16(b[2*i])|uint16(b[2*i+1])<<8)) / 32768
	}
	if err == io.ErrUnexpectedEOF {
		err = nil
		if got == 0 {
			err = io.EOF
		}
	}
	if got == 0 && err == nil {
		err = io.EOF
	}
	return got / 2, err
}

type vorbisDecoder struct{ r *oggvorbis.Reader }

func newVorbisDecoder(f *os.File) (decoder, error) {
	r, err := oggvorbis.NewReader(bufio.NewReaderSize(f, 256<<10))
	if err != nil {
		return nil, i18n.New("convert.badOgg", err)
	}
	return &vorbisDecoder{r: r}, nil
}

func (v *vorbisDecoder) Info() info {
	return info{Rate: v.r.SampleRate(), Channels: v.r.Channels(), Bits: 16, Frames: v.r.Length()}
}

func (v *vorbisDecoder) Next(dst []float32) (int, error) {
	n, err := v.r.Read(dst)
	if n > 0 && err == io.EOF {
		err = nil
	}
	return n, err
}

type flacDecoder struct {
	s    *flac.Stream
	bits int
	ch   int
	buf  []float32
}

func newFLACDecoder(f *os.File) (decoder, error) {
	s, err := flac.NewSeek(f)
	if err != nil {
		return nil, i18n.New("convert.badFlac", err)
	}
	return &flacDecoder{s: s, bits: int(s.Info.BitsPerSample), ch: int(s.Info.NChannels)}, nil
}

func (d *flacDecoder) seek(frame int64) (int64, error) {
	got, err := d.s.Seek(uint64(frame))
	if err != nil {
		return 0, err
	}
	d.buf = nil
	return int64(got), nil
}

func (d *flacDecoder) Info() info {
	return info{Rate: int(d.s.Info.SampleRate), Channels: d.ch, Bits: d.bits, Frames: int64(d.s.Info.NSamples)}
}

func (d *flacDecoder) Next(dst []float32) (int, error) {
	if len(d.buf) == 0 {
		fr, err := d.s.ParseNext()
		if err != nil {
			return 0, err
		}
		scale := float32(int64(1) << (d.bits - 1))
		d.buf = make([]float32, 0, int(fr.BlockSize)*d.ch)
		for i := 0; i < int(fr.BlockSize); i++ {
			for c := 0; c < d.ch; c++ {
				d.buf = append(d.buf, float32(fr.Subframes[c].Samples[i])/scale)
			}
		}
	}
	n := copy(dst[:len(dst)/d.ch*d.ch], d.buf)
	d.buf = d.buf[n:]
	return n, nil
}
