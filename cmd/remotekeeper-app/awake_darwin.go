package main

import (
	"os"
	"os/exec"
	"strconv"
)

// On macOS `caffeinate -i` holds an "prevent idle sleep" assertion; -w ends
// it when the app exits, even if the app is killed.
type sys struct{ cmd *exec.Cmd }

func (s *sys) set(on bool) error {
	if !on {
		if s.cmd != nil && s.cmd.Process != nil {
			_ = s.cmd.Process.Kill()
			_ = s.cmd.Wait()
		}
		s.cmd = nil
		return nil
	}
	cmd := exec.Command("/usr/bin/caffeinate", "-i", "-w", strconv.Itoa(os.Getpid()))
	if err := cmd.Start(); err != nil {
		return err
	}
	s.cmd = cmd
	return nil
}
