//go:build !windows

package proc

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"
)

// Setup puts the child in its own process group so it can be stopped as a whole.
func Setup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// Stop asks the host to stop, then forces its whole process group.
// waitErr must deliver the result of cmd.Wait.
//
// The first ask (SIGINT, like Ctrl-C) goes to the host alone, not to its
// group. A Claude host shuts its sessions down itself and keeps them so
// they are reattached when it starts again. When the sessions got the
// signal too, they exited by themselves first, counted as finished
// ("Session completed") and were not reattached: the phone lost them.
// Only if the host is still there after hostGrace does the whole group
// get SIGTERM, then SIGKILL.
func Stop(pid int, waitErr <-chan error) {
	stopSteps(pid, waitErr, hostGrace, 5*time.Second)
}

// hostGrace is how long the host gets to stop its sessions (Claude waits
// for them for a few seconds before killing them).
const hostGrace = 20 * time.Second

func stopSteps(pid int, waitErr <-chan error, grace, termGrace time.Duration) {
	for _, step := range []struct {
		target int
		sig    syscall.Signal
		wait   time.Duration
	}{{pid, syscall.SIGINT, grace}, {-pid, syscall.SIGTERM, termGrace}} {
		_ = syscall.Kill(step.target, step.sig)
		select {
		case <-waitErr:
			return
		case <-time.After(step.wait):
		}
	}
	_ = syscall.Kill(-pid, syscall.SIGKILL)
	<-waitErr
}

// Alive reports whether a process with this pid exists.
func Alive(pid int) bool {
	return pid > 0 && syscall.Kill(pid, 0) == nil
}

// Lock takes an exclusive, non-blocking lock on path.
func Lock(path string) (func(), error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, fmt.Errorf("another `remotekeeper run` is already running (lock %s)", path)
	}
	return func() { _ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN); f.Close() }, nil
}

// HideConsole: only Windows opens console windows for child processes.
func HideConsole(cmd *exec.Cmd) *exec.Cmd { return cmd }
