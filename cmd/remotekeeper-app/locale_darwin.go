package main

import (
	"os/exec"
	"strings"
)

func systemLocaleJapanese() bool {
	out, err := exec.Command("defaults", "read", "-g", "AppleLanguages").Output()
	if err != nil {
		return false
	}
	// First preferred language, e.g. ( "ja-JP", "en-JP" )
	s := strings.TrimLeft(strings.TrimSpace(string(out)), "( \n\"")
	return strings.HasPrefix(strings.ToLower(s), "ja")
}
