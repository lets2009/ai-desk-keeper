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

// Setup starts a long-running host in its own process group.
//
// From the desktop app (which has no console) the host gets a console that
// has no window at all (CREATE_NO_WINDOW). Hiding a new console's window
// (SW_HIDE) is not enough: when Windows Terminal is the default terminal it
// opens a window or tab anyway, and closing it ends the host. With no
// window, the host's own children (git, bash, node) share the windowless
// console and open none either.
//
// From the CLI (a console program) the host shares our console, as before,
// so Ctrl-Break can reach it.
func Setup(cmd *exec.Cmd) {
	flags := uint32(windows.CREATE_NEW_PROCESS_GROUP)
	if !hasConsole() {
		flags |= windows.CREATE_NO_WINDOW
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: flags, HideWindow: true}
}

var procGetConsoleWindow = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetConsoleWindow")

// hasConsole reports whether this process is attached to a console.
func hasConsole() bool {
	if procGetConsoleWindow.Find() != nil {
		return false
	}
	h, _, _ := procGetConsoleWindow.Call()
	return h != 0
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
// run without opening a console window. Long-running hosts use Setup.
func HideConsole(cmd *exec.Cmd) *exec.Cmd {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.HideWindow = true
	cmd.SysProcAttr.CreationFlags |= windows.CREATE_NO_WINDOW
	return cmd
}
