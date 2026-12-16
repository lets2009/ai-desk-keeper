//go:build !windows

package main

import "log"

// removeLegacyApps: only Windows had installers under the old names.
func removeLegacyApps(*log.Logger) {}
