//go:build !windows && !darwin

package main

import "errors"

// Elsewhere the desktop environment decides; the setting is hidden.
type sys struct{}

func (s *sys) set(on bool) error {
	if on {
		return errors.New("not supported")
	}
	return nil
}
