package convert

import "math"

const sincLobes = 16

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// resampler converts interleaved stereo float frames with a windowed-sinc
// filter that low-passes below the lower Nyquist frequency. It keeps only a
// sliding window of input frames, so memory does not grow with length.
type resampler struct {
	from, to int64
	cutoff   float64
	half     int
	phases   int64
	step     int64
	tables   [][]float64
	next     frameSink

	buf      []float64 // interleaved stereo window
	bufStart int64     // absolute source frame of buf[0]
	outIdx   int64     // next output frame
	out      []float64
}

func newResampler(from, to int, next frameSink) *resampler {
	g := gcd(int64(from), int64(to))
	r := &resampler{
		from: int64(from), to: int64(to),
		cutoff: math.Min(1, float64(to)/float64(from)),
		phases: int64(to) / g, step: int64(from) / g,
		next: next,
	}
	r.half = int(math.Ceil(sincLobes / r.cutoff))
	r.tables = make([][]float64, r.phases)
	return r
}

// weights returns the normalised filter taps for a fractional source position
// of phase/phases frames past an integer frame.
func (r *resampler) weights(phase int64) []float64 {
	if w := r.tables[phase]; w != nil {
		return w
	}
	frac := float64(phase) / float64(r.phases)
	n := 2 * r.half
	w := make([]float64, n)
	sum := 0.0
	for k := 0; k < n; k++ {
		x := float64(k-r.half+1) - frac
		v := r.cutoff * sinc(r.cutoff*x) * blackman(x/float64(r.half))
		w[k] = v
		sum += v
	}
	for k := range w {
		w[k] /= sum
	}
	r.tables[phase] = w
	return w
}

func sinc(x float64) float64 {
	if x == 0 {
		return 1
	}
	return math.Sin(math.Pi*x) / (math.Pi * x)
}

// blackman is the window over u in [-1, 1].
func blackman(u float64) float64 {
	if u <= -1 || u >= 1 {
		return 0
	}
	p := math.Pi * (u + 1)
	return 0.42 - 0.5*math.Cos(p) + 0.08*math.Cos(2*p)
}

func (r *resampler) push(stereo []float64) error {
	r.buf = append(r.buf, stereo...)
	return r.produce(-1)
}

// produce emits output frames whose filter input is fully buffered, or, when
// limit >= 0, every output frame below limit (missing input counts as zero).
func (r *resampler) produce(limit int64) error {
	have := r.bufStart + int64(len(r.buf)/2)
	for {
		if limit >= 0 && r.outIdx >= limit {
			break
		}
		num := r.outIdx * r.step
		pos, phase := num/r.phases, num%r.phases
		if limit < 0 && pos+int64(r.half) >= have {
			break
		}
		w := r.weights(phase)
		base := pos - int64(r.half) + 1
		var accL, accR float64
		for k, wk := range w {
			f := base + int64(k) - r.bufStart
			if f < 0 || f >= int64(len(r.buf)/2) {
				continue
			}
			accL += wk * r.buf[2*f]
			accR += wk * r.buf[2*f+1]
		}
		r.out = append(r.out, accL, accR)
		r.outIdx++
		if len(r.out) >= chunkFrames*2 {
			if err := r.next.push(r.out); err != nil {
				return err
			}
			r.out = r.out[:0]
		}
	}
	// Drop input that no future output frame can reach.
	keepFrom := (r.outIdx*r.step)/r.phases - int64(r.half) + 1
	if drop := keepFrom - r.bufStart; drop > chunkFrames {
		drop = min(drop, int64(len(r.buf)/2))
		n := copy(r.buf, r.buf[2*drop:])
		r.buf = r.buf[:n]
		r.bufStart += drop
	}
	return nil
}

// finish emits the remaining output for srcFrames input frames.
func (r *resampler) finish(srcFrames int64) error {
	total := (srcFrames*r.to + r.from/2) / r.from
	if err := r.produce(total); err != nil {
		return err
	}
	if len(r.out) > 0 {
		err := r.next.push(r.out)
		r.out = r.out[:0]
		return err
	}
	return nil
}
