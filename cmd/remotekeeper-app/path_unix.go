//go:build !windows

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// fixPath gives the app the same PATH as the user's terminal. Apps started
// from the Dock, Finder or a desktop launcher get a minimal PATH, so CLIs in
// ~/.local/bin, /opt/homebrew/bin and the like would not be found.
func fixPath() {
	seen := map[string]bool{}
	var dirs []string
	add := func(list string) {
		for _, d := range filepath.SplitList(list) {
			if d != "" && !seen[d] {
				seen[d] = true
				dirs = append(dirs, d)
			}
		}
	}
	add(os.Getenv("PATH"))
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/sh"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	const marker = "__REMOTEKEEPER_PATH__"
	out, err := exec.CommandContext(ctx, shell, "-l", "-i", "-c", "echo "+marker+"$PATH").Output()
	if err == nil {
		if i := strings.LastIndex(string(out), marker); i >= 0 {
			add(strings.TrimSpace(strings.SplitN(string(out)[i+len(marker):], "\n", 2)[0]))
		}
	}
	home, _ := os.UserHomeDir()
	add(strings.Join([]string{
		filepath.Join(home, ".local", "bin"),
		"/opt/homebrew/bin", "/usr/local/bin",
		filepath.Join(home, ".npm-global", "bin"),
		filepath.Join(home, ".nodebrew", "current", "bin"),
		"/usr/bin", "/bin", "/usr/sbin", "/sbin",
	}, string(filepath.ListSeparator)))
	os.Setenv("PATH", strings.Join(dirs, string(filepath.ListSeparator)))
}
