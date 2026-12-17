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

// Stop asks the process group to stop (SIGINT, like Ctrl-C), then forces it.
// waitErr must deliver the result of cmd.Wait.
func Stop(pid int, waitErr <-chan error) {
	for _, step := range []struct {
		sig  syscall.Signal
		wait time.Duration
	}{{syscall.SIGINT, 10 * time.Second}, {syscall.SIGTERM, 5 * time.Second}} {
		_ = syscall.Kill(-pid, step.sig)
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
