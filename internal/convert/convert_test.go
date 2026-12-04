package convert

import (
	"bytes"
	"context"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func run(t *testing.T, src string, r Range) (Result, string) {
	t.Helper()
	dst := filepath.Join(t.TempDir(), "out.wav")
	res, err := Convert(context.Background(), src, dst, r, nil)
	if err != nil {
		t.Fatal(err)
	}
	f, _ := readPCM(t, dst)
	if f != Format {
		t.Fatalf("format %+v", f)
	}
	return res, dst
}

func TestCompressedFormats(t *testing.T) {
	for _, file := range []string{"tone.mp3", "tone16.flac", "tone24.flac", "tone.ogg"} {
		t.Run(file, func(t *testing.T) {
			res, dst := run(t, filepath.Join("testdata", file), Range{})
			if res.DurationMs < 950 || res.DurationMs > 1100 {
				t.Fatalf("duration %d", res.DurationMs)
			}
			_, ch := readPCM(t, dst)
			// Left carries 440 Hz and right 880 Hz.
			l, r := crossings(ch[0]), crossings(ch[1])
			if l < 800 || l > 960 || r < l*3/2 {
				t.Fatalf("channels/frequency wrong: left %d right %d", l, r)
			}
			if _, ok := res.Loudness.LUFS(); !ok || res.Loudness.Peak < 0.1 {
				t.Fatal("loudness not measured")
			}
		})
	}
}

func TestOpusRejected(t *testing.T) {
	if _, err := Convert(context.Background(), filepath.Join("testdata", "tone-opus.ogg"), filepath.Join(t.TempDir(), "o.wav"), Range{}, nil); err == nil {
		t.Fatal("opus accepted")
	}
}

func TestResample48k(t *testing.T) {
	const n = 48000
	src := makeWAV(t, 1, 24, 2, 48000, n, func(i, _ int) float64 { return 0.5 * math.Sin(2*math.Pi*1000*float64(i)/48000) })
	res, dst := run(t, src, Range{})
	_, ch := readPCM(t, dst)
	if want := (n*44100 + 24000) / 48000; len(ch[0]) != want {
		t.Fatalf("length %d want %d", len(ch[0]), want)
	}
	if c := crossings(ch[0]); c < 1995 || c > 2005 {
		t.Fatalf("frequency changed: %d crossings", c)
	}
	peak := 0.0
	for _, v := range ch[0][1000 : len(ch[0])-1000] {
		peak = math.Max(peak, math.Abs(v))
	}
	if math.Abs(peak-0.5) > 0.01 {
		t.Fatalf("amplitude %f", peak)
	}
	if res.DurationMs != 1000 {
		t.Fatalf("duration %d", res.DurationMs)
	}
}

func noise(ch []float64) (rmsDB, mean float64, nonzero int) {
	var sum, sq float64
	for _, v := range ch {
		sum += v
		sq += v * v
		if v != 0 {
			nonzero++
		}
	}
	n := float64(len(ch))
	return 10 * math.Log10(sq/n+1e-30), sum / n, nonzero
}

func TestDither(t *testing.T) {
	for _, tc := range []struct {
		name       string
		bits, rate int
	}{{"24-bit", 24, 44100}, {"48k 16-bit", 16, 48000}, {"float", 32, 44100}} {
		t.Run(tc.name, func(t *testing.T) {
			tag := 1
			if tc.name == "float" {
				tag = 3
			}
			src := makeWAV(t, tag, tc.bits, 2, tc.rate, 100000, func(int, int) float64 { return 0 })
			_, dst := run(t, src, Range{})
			_, ch := readPCM(t, dst)
			db, mean, nz := noise(ch[0])
			if nz == 0 || db < -102 || db > -92 || math.Abs(mean) > 2.0/32768 {
				t.Fatalf("dither floor %.1f dBFS, mean %g, nonzero %d", db, mean, nz)
			}
		})
	}
}

func TestBitExactAndMono(t *testing.T) {
	val := func(i, c int) float64 { return float64((i*7919+c*104729)%65535-32767) / 32767 }
	src := makeWAV(t, 1, 16, 2, 44100, 5000, val)
	_, dst := run(t, src, Range{})
	_, ch := readPCM(t, dst)
	for i := 0; i < 5000; i++ {
		for c := 0; c < 2; c++ {
			if want := math.Round(val(i, c)*32767) / 32768; ch[c][i] != want {
				t.Fatalf("frame %d ch %d: %v want %v", i, c, ch[c][i], want)
			}
		}
	}
	mono := makeWAV(t, 1, 16, 1, 44100, 5000, val)
	_, dst = run(t, mono, Range{})
	_, ch = readPCM(t, dst)
	for i := range ch[0] {
		if want := math.Round(val(i, 0)*32767) / 32768; ch[0][i] != want || ch[1][i] != want {
			t.Fatalf("mono frame %d not duplicated exactly", i)
		}
	}
}

func TestMultichannelMixdown(t *testing.T) {
	src := makeWAV(t, 1, 16, 4, 44100, 1000, func(_, c int) float64 { return []float64{0.2, -0.2, 0.4, -0.4}[c] })
	_, dst := run(t, src, Range{})
	_, ch := readPCM(t, dst)
	if math.Abs(ch[0][10]-0.3) > 0.001 || math.Abs(ch[1][10]+0.3) > 0.001 {
		t.Fatalf("mixdown %f %f", ch[0][10], ch[1][10])
	}
}

func TestRangeExtraction(t *testing.T) {
	ramp := func(i, c int) float64 { return float64(i%30000+c) / 32767 }
	src := makeWAV(t, 1, 16, 2, 44100, 10000, ramp)
	res, dst := run(t, src, Range{StartFrame: 1000, EndFrame: 3000})
	_, ch := readPCM(t, dst)
	if len(ch[0]) != 2000 || res.DurationMs != 2000*1000/44100 {
		t.Fatalf("length %d", len(ch[0]))
	}
	if ch[0][0] != 1000.0/32768 || ch[1][1999] != 3000.0/32768 {
		t.Fatalf("wrong frames: %v %v", ch[0][0]*32768, ch[1][1999]*32768)
	}
	_, dst = run(t, src, Range{StartFrame: 9000})
	if _, ch = readPCM(t, dst); len(ch[0]) != 1000 {
		t.Fatalf("to-EOF length %d", len(ch[0]))
	}
	if _, err := Convert(context.Background(), src, filepath.Join(t.TempDir(), "x.wav"), Range{StartFrame: 20000}, nil); err == nil {
		t.Fatal("range past EOF accepted")
	}
}

func TestFLACRangeMatchesFull(t *testing.T) {
	src := filepath.Join("testdata", "tone16.flac")
	_, full := run(t, src, Range{})
	_, part := run(t, src, Range{StartFrame: 10000, EndFrame: 20000})
	_, a := readPCM(t, full)
	_, b := readPCM(t, part)
	if len(b[0]) != 10000 {
		t.Fatalf("length %d", len(b[0]))
	}
	for i := range b[0] {
		if b[0][i] != a[0][10000+i] || b[1][i] != a[1][10000+i] {
			t.Fatalf("frame %d differs after seek", i)
		}
	}
}

func TestCancelRemovesOutput(t *testing.T) {
	src := makeWAV(t, 1, 16, 2, 48000, 50000, func(int, int) float64 { return 0.1 })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	dst := filepath.Join(t.TempDir(), "out.wav")
	if _, err := Convert(ctx, src, dst, Range{}, nil); err == nil {
		t.Fatal("cancel ignored")
	}
	if _, err := os.Stat(dst); err == nil {
		t.Fatal("output left behind")
	}
}

func TestTooLarge(t *testing.T) {
	old := maxDataBytes
	maxDataBytes = 1000
	defer func() { maxDataBytes = old }()
	src := makeWAV(t, 1, 16, 2, 44100, 5000, func(int, int) float64 { return 0 })
	dst := filepath.Join(t.TempDir(), "out.wav")
	if _, err := Convert(context.Background(), src, dst, Range{}, nil); err == nil {
		t.Fatal("over limit accepted")
	}
	if _, err := os.Stat(dst); err == nil {
		t.Fatal("output left behind")
	}
}

func TestLongResampleWithinMemoryBudget(t *testing.T) {
	if testing.Short() {
		t.Skip("long")
	}
	// Five minutes of 48 kHz stereo 24-bit silence in a sparse file.
	const frames = 48000 * 300
	path := filepath.Join(t.TempDir(), "long.wav")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	dataLen := uint32(frames * 6)
	var h bytes.Buffer
	h.WriteString("RIFF")
	_ = binary.Write(&h, binary.LittleEndian, 36+dataLen)
	h.WriteString("WAVEfmt ")
	for _, v := range []any{uint32(16), uint16(1), uint16(2), uint32(48000), uint32(288000), uint16(6), uint16(24)} {
		_ = binary.Write(&h, binary.LittleEndian, v)
	}
	h.WriteString("data")
	_ = binary.Write(&h, binary.LittleEndian, dataLen)
	_, _ = f.Write(h.Bytes())
	_ = f.Truncate(int64(44 + dataLen))
	f.Close()

	runtime.GC()
	var peak uint64
	sample := func() {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		peak = max(peak, m.HeapAlloc)
	}
	dst := filepath.Join(t.TempDir(), "out.wav")
	res, err := Convert(context.Background(), path, dst, Range{}, func(int64, int64) { sample() })
	if err != nil {
		t.Fatal(err)
	}
	sample()
	if peak > 64<<20 {
		t.Fatalf("peak heap %d MB", peak>>20)
	}
	if res.DurationMs != 300000 {
		t.Fatalf("duration %d", res.DurationMs)
	}
}
