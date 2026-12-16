// Package notify shows a desktop notification. It is best effort: when the
// desktop has no notification tool (a server, a service without a session),
// nothing happens.
package notify

import (
	"os/exec"
	"runtime"
	"strings"
)

// Send shows title and body as a desktop notification.
func Send(title, body string) error {
	switch runtime.GOOS {
	case "darwin":
		q := func(s string) string {
			return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
		}
		return exec.Command("osascript", "-e", "display notification "+q(body)+" with title "+q(title)).Run()
	case "linux":
		if p, err := exec.LookPath("notify-send"); err == nil {
			return exec.Command(p, title, body).Run()
		}
	}
	return nil
}
