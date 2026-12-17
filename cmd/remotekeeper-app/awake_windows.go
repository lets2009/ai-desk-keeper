package main

import (
	"runtime"

	"golang.org/x/sys/windows"
)

// On Windows the "keep the system awake" request belongs to a thread, so
// one locked thread owns it for the life of the app.
type sys struct{ req chan bool }

var procSetThreadExecutionState = windows.NewLazySystemDLL("kernel32.dll").NewProc("SetThreadExecutionState")

const (
	esContinuous     = 0x80000000
	esSystemRequired = 0x00000001
)

func (s *sys) set(on bool) error {
	if err := procSetThreadExecutionState.Find(); err != nil {
		return err
	}
	if s.req == nil {
		s.req = make(chan bool)
		go func(req <-chan bool) {
			runtime.LockOSThread()
			for on := range req {
				flags := uintptr(esContinuous)
				if on {
					flags |= esSystemRequired
				}
				procSetThreadExecutionState.Call(flags)
			}
		}(s.req)
	}
	s.req <- on
	return nil
}
