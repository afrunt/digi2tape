package sideplayer

// Acquire takes a logind idle and sleep inhibitor lock through systemd-inhibit.
func (SystemInhibitor) Acquire(reason string) (func(), error) {
	return command("systemd-inhibit", "--what=idle:sleep", "--who=digi2tape", "--why="+reason, "--mode=block",
		"sh", "-c", "while kill -0 "+pid()+" 2>/dev/null; do sleep 5; done")
}
