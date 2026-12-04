// Package testaudio writes small audio fixtures for tests.
package testaudio

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"

	"github.com/mewkiz/flac"
	"github.com/mewkiz/flac/frame"
	"github.com/mewkiz/flac/meta"
)

// Sine returns a stereo 16-bit sample function at freq Hz and amplitude amp.
func Sine(rate int, freq, amp float64) func(i, ch int) int32 {
	return func(i, _ int) int32 {
		return int32(math.Round(amp * 32767 * math.Sin(2*math.Pi*freq*float64(i)/float64(rate))))
	}
}

// WriteFLAC writes a stereo 16-bit FLAC with optional Vorbis comment tags.
func WriteFLAC(path string, rate, frames int, tags [][2]string, sample func(i, ch int) int32) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	info := &meta.StreamInfo{BlockSizeMin: 4096, BlockSizeMax: 4096, SampleRate: uint32(rate), NChannels: 2, BitsPerSample: 16, NSamples: uint64(frames)}
	var blocks []*meta.Block
	if len(tags) > 0 {
		blocks = append(blocks, &meta.Block{Header: meta.Header{Type: meta.TypeVorbisComment, Length: 1}, Body: &meta.VorbisComment{Vendor: "test", Tags: tags}})
	}
	enc, err := flac.NewEncoder(f, info, blocks...)
	if err != nil {
		return err
	}
	for off := 0; off < frames; off += 4096 {
		n := min(4096, frames-off)
		fr := &frame.Frame{Header: frame.Header{HasFixedBlockSize: true, BlockSize: uint16(n), SampleRate: uint32(rate), Channels: frame.ChannelsLR, BitsPerSample: 16}}
		for c := 0; c < 2; c++ {
			s := make([]int32, n)
			for i := range s {
				s[i] = sample(off+i, c)
			}
			fr.Subframes = append(fr.Subframes, &frame.Subframe{SubHeader: frame.SubHeader{Pred: frame.PredVerbatim}, Samples: s, NSamples: n})
		}
		if err := enc.WriteFrame(fr); err != nil {
			return err
		}
	}
	return enc.Close()
}

// WriteWAV writes a 16-bit PCM WAV with the given channel count.
func WriteWAV(path string, rate, channels, frames int, sample func(i, ch int) int32) error {
	var data bytes.Buffer
	for i := 0; i < frames; i++ {
		for c := 0; c < channels; c++ {
			_ = binary.Write(&data, binary.LittleEndian, int16(sample(i, c)))
		}
	}
	var h bytes.Buffer
	le := func(v any) { _ = binary.Write(&h, binary.LittleEndian, v) }
	h.WriteString("RIFF")
	le(uint32(36 + data.Len()))
	h.WriteString("WAVEfmt ")
	le(uint32(16))
	le(uint16(1))
	le(uint16(channels))
	le(uint32(rate))
	le(uint32(rate * channels * 2))
	le(uint16(channels * 2))
	le(uint16(16))
	h.WriteString("data")
	le(uint32(data.Len()))
	h.Write(data.Bytes())
	return os.WriteFile(path, h.Bytes(), 0o644)
}
