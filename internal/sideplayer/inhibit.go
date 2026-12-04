package sideplayer

import (
	"os"
	"os/exec"
	"strconv"
)

// SystemInhibitor keeps the OS from idle and display sleep, best effort.
type SystemInhibitor struct{}

// command runs a helper process that holds the inhibition while it lives.
func command(name string, args ...string) (func(), error) {
	path, err := exec.LookPath(name)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(path, args...)
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	done := make(chan struct{})
	go func() { _ = cmd.Wait(); close(done) }()
	return func() {
		_ = cmd.Process.Kill()
		<-done
	}, nil
}

func pid() string { return strconv.Itoa(os.Getpid()) }
