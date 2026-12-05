package wav

// SilenceBounds finds the audible range of an envelope (one RMS level in dBFS
// per windowMs) of a totalMs-long track. Windows at or below thresholdDB are
// silent. It returns how much to trim from the start and the end, keeping
// padMs of the silence next to the audible range; silent reports a track
// without any audible window (both trims are then 0).
func SilenceBounds(env []float32, windowMs int, totalMs int64, thresholdDB float32, padMs int64) (startMs, endMs int64, silent bool) {
	first, last := -1, -1
	for i, v := range env {
		if v > thresholdDB {
			if first < 0 {
				first = i
			}
			last = i
		}
	}
	if first < 0 {
		return 0, 0, true
	}
	w := int64(windowMs)
	startMs = max(int64(first)*w-padMs, 0)
	endMs = max(totalMs-min(int64(last+1)*w, totalMs)-padMs, 0)
	return startMs, endMs, false
}
