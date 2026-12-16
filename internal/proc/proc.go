// Package proc hides the OS differences in starting, stopping and locking.
package proc

import "time"

// politeStop asks a process to stop, then forces it. When the ask cannot be
// delivered (a Windows GUI app has no console for Ctrl-Break) it does not wait
// for nothing: it forces at once. waitErr delivers the result of cmd.Wait.
func politeStop(ask func() error, force func(), waitErr <-chan error, grace, after time.Duration) {
	if ask() == nil {
		select {
		case <-waitErr:
			return
		case <-time.After(grace):
		}
	}
	force()
	select {
	case <-waitErr:
	case <-time.After(after):
	}
}
