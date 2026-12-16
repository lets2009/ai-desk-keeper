package main

import (
	"strings"
	"syscall"
	"unsafe"
)

func systemLocaleJapanese() bool {
	proc := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultLocaleName")
	buf := make([]uint16, 85)
	r, _, _ := proc.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if r == 0 {
		return false
	}
	return strings.HasPrefix(strings.ToLower(syscall.UTF16ToString(buf)), "ja")
}
