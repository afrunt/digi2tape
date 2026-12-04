package convert

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/afrunt/digi2tape/internal/wav"
)

// readPCM returns the format and de-interleaved samples (scaled to [-1,1]) of a WAV written by Convert.
func readPCM(t *testing.T, path string) (wav.Format, [][]float64) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	f, data, err := wav.Inspect(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	bps := f.BitDepth / 8
	out := make([][]float64, f.Channels)
	for i := 0; i < int(data)/f.BlockAlign(); i++ {
		for c := 0; c < f.Channels; c++ {
			p := b[44+(i*f.Channels+c)*bps:]
			if bps == 2 {
				out[c] = append(out[c], float64(int16(binary.LittleEndian.Uint16(p)))/32768)
			} else {
				v := int32(p[0]) | int32(p[1])<<8 | int32(int8(p[2]))<<16
				out[c] = append(out[c], float64(v)/8388608)
			}
		}
	}
	return f, out
}

func crossings(s []float64) int {
	n := 0
	for i := 1; i < len(s); i++ {
		if (s[i-1] < 0) != (s[i] < 0) {
			n++
		}
	}
	return n
}

// makeWAV writes a synthetic WAV. tag is 1 (PCM), 3 (float) or 0xFFFE (extensible PCM).
func makeWAV(t *testing.T, tag, bits, channels, rate, frames int, sample func(frame, ch int) float64) string {
	t.Helper()
	bps := bits / 8
	var data bytes.Buffer
	for i := 0; i < frames; i++ {
		for c := 0; c < channels; c++ {
			v := sample(i, c)
			switch {
			case tag == 3:
				_ = binary.Write(&data, binary.LittleEndian, float32(v))
			case bits == 8:
				data.WriteByte(byte(int(math.Round(v*127)) + 128))
			case bits == 16:
				_ = binary.Write(&data, binary.LittleEndian, int16(math.Round(v*32767)))
			case bits == 24:
				x := int32(math.Round(v * 8388607))
				data.Write([]byte{byte(x), byte(x >> 8), byte(x >> 16)})
			default:
				_ = binary.Write(&data, binary.LittleEndian, int32(math.Round(v*2147483647)))
			}
		}
	}
	var fmtc bytes.Buffer
	le := func(v any) { _ = binary.Write(&fmtc, binary.LittleEndian, v) }
	le(uint16(tag))
	le(uint16(channels))
	le(uint32(rate))
	le(uint32(rate * channels * bps))
	le(uint16(channels * bps))
	le(uint16(bits))
	if tag == 0xFFFE {
		le(uint16(22))
		le(uint16(bits))
		le(uint32(0))
		le(uint16(1)) // sub-format PCM
		fmtc.Write([]byte{0, 0, 0, 0, 0x10, 0, 0x80, 0, 0, 0xAA, 0, 0x38, 0x9B, 0x71})
	}
	var out bytes.Buffer
	out.WriteString("RIFF")
	_ = binary.Write(&out, binary.LittleEndian, uint32(4+8+fmtc.Len()+8+data.Len()))
	out.WriteString("WAVEfmt ")
	_ = binary.Write(&out, binary.LittleEndian, uint32(fmtc.Len()))
	out.Write(fmtc.Bytes())
	out.WriteString("data")
	_ = binary.Write(&out, binary.LittleEndian, uint32(data.Len()))
	out.Write(data.Bytes())
	path := filepath.Join(t.TempDir(), "in.wav")
	if err := os.WriteFile(path, out.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

