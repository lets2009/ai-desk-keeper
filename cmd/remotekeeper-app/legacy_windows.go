//go:build windows

package main

import (
	"errors"
	"log"
	"os/exec"
	"strconv"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// removeLegacyApps stops an old copy of this app and removes its logon entry.
// The installer does the full clean-up; this covers an exe replaced by hand.
// Failures are logged and never stop the start.
func removeLegacyApps(logger *log.Logger) {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
	if err != nil {
		logger.Printf("old app clean-up: open Run key: %v", err)
	} else {
		for _, a := range legacyApps {
			err := k.DeleteValue(a.runValue)
			switch {
			case err == nil:
				logger.Printf("old app clean-up: removed logon entry %q", a.runValue)
			case !errors.Is(err, registry.ErrNotExist):
				logger.Printf("old app clean-up: remove logon entry %q: %v", a.runValue, err)
			}
		}
		k.Close()
	}

	pids, err := legacyPIDs()
	if err != nil {
		logger.Printf("old app clean-up: list processes: %v", err)
		return
	}
	for _, pid := range pids {
		logger.Printf("old app clean-up: stopping the old app (pid %d)", pid)
		taskkill(pid, false)
		for i := 0; i < 15 && procAlive(pid); i++ {
			time.Sleep(100 * time.Millisecond)
		}
		if procAlive(pid) {
			taskkill(pid, true)
		}
	}
}

func legacyPIDs() ([]uint32, error) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(snap)
	var e windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	var pids []uint32
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		if legacyExe(windows.UTF16ToString(e.ExeFile[:])) {
			pids = append(pids, e.ProcessID)
		}
	}
	if !errors.Is(err, windows.ERROR_NO_MORE_FILES) {
		return pids, err
	}
	return pids, nil
}

func taskkill(pid uint32, force bool) {
	args := []string{"/T", "/PID", strconv.Itoa(int(pid))}
	if force {
		args = append([]string{"/F"}, args...)
	}
	cmd := exec.Command("taskkill", args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	_ = cmd.Run()
}

func procAlive(pid uint32) bool {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	var code uint32
	return windows.GetExitCodeProcess(h, &code) == nil && code == 259 // STILL_ACTIVE
}
