package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// openTerminal opens a terminal window in dir running the agent's CLI, so
// the user can do the one-time setup (sign-in, trusting the folder)
// themselves. remotekeeper never does it for them.
func openTerminal(dir, bin string, args ...string) error {
	switch runtime.GOOS {
	case "darwin":
		script := fmt.Sprintf(`tell application "Terminal"
	activate
	do script "cd " & quoted form of %q & " && " & %q
end tell`, dir, shCommand(bin, args))
		return exec.Command("osascript", "-e", script).Run()
	case "windows":
		// start "<title>" /D <dir> cmd /k <bin>
		return exec.Command("cmd", append([]string{"/c", "start", "AI Remote Keeper", "/D", dir, "cmd", "/k", bin}, args...)...).Start()
	default:
		shell := os.Getenv("SHELL")
		if shell == "" {
			shell = "/bin/sh"
		}
		inner := fmt.Sprintf("%s; exec %s", shCommand(bin, args), shQuote(shell))
		candidates := [][]string{
			{"x-terminal-emulator", "-e", "sh", "-c", inner},
			{"gnome-terminal", "--", "sh", "-c", inner},
			{"konsole", "-e", "sh", "-c", inner},
			{"xfce4-terminal", "-x", "sh", "-c", inner},
			{"kitty", "sh", "-c", inner},
			{"alacritty", "-e", "sh", "-c", inner},
			{"xterm", "-e", "sh", "-c", inner},
		}
		for _, c := range candidates {
			if _, err := exec.LookPath(c[0]); err != nil {
				continue
			}
			cmd := exec.Command(c[0], c[1:]...)
			cmd.Dir = dir
			return cmd.Start()
		}
		return errors.New("no terminal emulator found")
	}
}

func shCommand(bin string, args []string) string {
	parts := []string{shQuote(bin)}
	for _, a := range args {
		parts = append(parts, shQuote(a))
	}
	return strings.Join(parts, " ")
}

func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// openApp brings a desktop app to the front (macOS: open -a).
func openApp(name string) error {
	if runtime.GOOS != "darwin" {
		return fmt.Errorf("open %s yourself", name)
	}
	return exec.Command("open", "-a", name).Run()
}

// openFolder shows a folder in the file manager.
func openFolder(dir string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", dir).Run()
	case "windows":
		// explorer.exe exits with 1 even when it worked: do not wait for it.
		return exec.Command("explorer.exe", dir).Start()
	default:
		return exec.Command("xdg-open", dir).Start()
	}
}
