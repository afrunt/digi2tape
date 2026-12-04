package sideplayer

import (
	"runtime"
	"syscall"
)

const (
	esContinuous      = 0x80000000
	esSystemRequired  = 0x00000001
	esDisplayRequired = 0x00000002
)

var setThreadExecutionState = syscall.NewLazyDLL("kernel32.dll").NewProc("SetThreadExecutionState")

// Acquire sets the thread execution state on a dedicated OS thread, which
// holds it until release.
func (SystemInhibitor) Acquire(string) (func(), error) {
	if err := setThreadExecutionState.Find(); err != nil {
		return nil, err
	}
	stop, errc := make(chan struct{}), make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		if r, _, err := setThreadExecutionState.Call(esContinuous | esSystemRequired | esDisplayRequired); r == 0 {
			errc <- err
			return
		}
		errc <- nil
		<-stop
		setThreadExecutionState.Call(esContinuous)
	}()
	if err := <-errc; err != nil {
		return nil, err
	}
	return func() { close(stop) }, nil
}
