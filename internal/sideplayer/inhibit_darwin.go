package sideplayer

// Acquire holds a display and idle sleep power assertion through caffeinate,
// which exits by itself if the app dies.
func (SystemInhibitor) Acquire(string) (func(), error) {
	return command("caffeinate", "-d", "-i", "-w", pid())
}
