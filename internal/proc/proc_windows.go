//go:build windows

package proc

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

// Setup starts the child in a new process group without a console window,
// so Ctrl-Break can be sent to it alone.
func Setup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.CREATE_NEW_PROCESS_GROUP,
		HideWindow:    true,
	}
}

// Stop sends Ctrl-Break to the child's group and gives it ctrlBreakGrace,
// then kills the process tree. Only a console program (the CLI) can send
// Ctrl-Break; the GUI app has no console, so it kills at once instead of
// waiting for nothing.
func Stop(pid int, waitErr <-chan error) {
	politeStop(
		func() error { return windows.GenerateConsoleCtrlEvent(windows.CTRL_BREAK_EVENT, uint32(pid)) },
		func() {
			_ = HideConsole(exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(pid))).Run()
		},
		waitErr, ctrlBreakGrace, 10*time.Second)
}

const ctrlBreakGrace = 3 * time.Second

// Alive reports whether a process with this pid is still running.
func Alive(pid int) bool {
	if pid <= 0 {
		return false
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	var code uint32
	if err := windows.GetExitCodeProcess(h, &code); err != nil {
		return false
	}
	return code == 259 // STILL_ACTIVE
}

// Lock takes an exclusive, non-blocking lock on path.
func Lock(path string) (func(), error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	ol := new(windows.Overlapped)
	h := windows.Handle(f.Fd())
	if err := windows.LockFileEx(h, windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, ol); err != nil {
		f.Close()
		return nil, fmt.Errorf("another `remotekeeper run` is already running (lock %s)", path)
	}
	return func() { _ = windows.UnlockFileEx(h, 0, 1, 0, ol); f.Close() }, nil
}

// HideConsole makes a short-lived console command (a status check, taskkill)
// run without opening a console window. Use Setup for long-running hosts:
// they keep a hidden console that their own children share.
func HideConsole(cmd *exec.Cmd) *exec.Cmd {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.HideWindow = true
	cmd.SysProcAttr.CreationFlags |= windows.CREATE_NO_WINDOW
	return cmd
}
