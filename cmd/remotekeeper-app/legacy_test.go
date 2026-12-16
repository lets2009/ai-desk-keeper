package main

import "testing"

func TestLegacyExe(t *testing.T) {
	for name, want := range map[string]bool{
		"AIDeskKeeper.exe":   true,
		"aideskkeeper.EXE":   true,
		"MachiukeAI.exe":     true,
		"AIRemoteKeeper.exe": false,
		"deskkeeper.exe":     false, // the old CLI may be run on purpose; leave it
		"":                   false,
	} {
		if got := legacyExe(name); got != want {
			t.Errorf("legacyExe(%q) = %v, want %v", name, got, want)
		}
	}
}
