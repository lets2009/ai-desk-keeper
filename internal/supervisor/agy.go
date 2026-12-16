package supervisor

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/lets2009/ai-remote-keeper/internal/config"
	"github.com/lets2009/ai-remote-keeper/internal/state"
)

const agyPollInterval = time.Minute

var agyStatusRe = regexp.MustCompile(`(?i)daemon status:\s*(.+)`)

// AgyStatus runs `agy remote-control status` and returns the daemon status
// text (e.g. "running", "not running") plus the raw output.
func AgyStatus(ctx context.Context, bin string) (status, raw string, err error) {
	cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, bin, "remote-control", "status").CombinedOutput()
	raw = strings.TrimSpace(string(out))
	if m := agyStatusRe.FindStringSubmatch(raw); m != nil {
		status = strings.ToLower(strings.TrimSpace(m[1]))
	}
	return status, raw, err
}

// runAgy makes sure the agy remote-control daemon is running. agy manages its
// own daemon, so machiuke only checks and starts it; it does not stop it.
// Every check that changes the picture and every start goes to the
// instance log, so the user can see what agy answered.
func (s *Supervisor) runAgy(ctx context.Context, in config.Instance) {
	bo := newBackoff()
	failedStarts := 0
	trustStart := false // agy said "daemon started" but its status is unreliable (Windows)
	lastLogged := ""
	logLine := func(format string, a ...any) {
		w, err := openLog(s.stateDir, in.Name)
		if err != nil {
			return
		}
		fmt.Fprintf(w, "%s %s\n", stamp(), fmt.Sprintf(format, a...))
		w.Close()
	}
	for {
		wait := agyPollInterval
		status, raw, err := AgyStatus(ctx, s.agyPath)
		if ctx.Err() != nil {
			s.store.Update(in.Name, func(st *state.Instance) { st.Status = state.Stopped })
			return
		}
		if line := "status: " + firstNonEmpty(status, raw, errString(err)); line != lastLogged {
			logLine("%s", line)
			lastLogged = line
		}
		if err == nil && (agyRunning(status) || status == "" || (trustStart && status != "not running")) {
			// No "Daemon status:" line at all (seen on Windows, where agy
			// cannot read its task status): not an error, so do not keep
			// starting it; the vendor's list shows whether it is online.
			unknown := status == "" || !agyRunning(status)
			bo.reset()
			failedStarts = 0
			s.store.Update(in.Name, func(st *state.Instance) {
				st.Agent = in.Agent
				st.Status = state.Running
				st.LastError, st.Hint = "", ""
				if unknown || trustStart {
					st.Hint = "agy does not report the daemon status here; check https://antigravity.google.com to see whether it is online"
				}
				st.CheckedAt = time.Now()
				st.NextRetryAt = time.Time{}
			})
		} else if failedStarts >= 2 {
			// agy said it started but never reported running. Starting it
			// again could pile up daemons; only keep watching until the user
			// fixes it (Fix in terminal) or presses Stop/Start.
			wait = maxBackoff
			s.store.Update(in.Name, func(st *state.Instance) {
				st.Status = state.Error
				st.CheckedAt = time.Now()
				st.NextRetryAt = time.Now().Add(wait)
			})
		} else {
			out, startErr := s.agyStart(ctx, in)
			logLine("agy %s -> %s", strings.Join(agyStartArgs(in), " "), firstNonEmpty(out, errString(startErr), "(no output)"))
			// Give the daemon a moment, then look again.
			select {
			case <-ctx.Done():
				s.store.Update(in.Name, func(st *state.Instance) { st.Status = state.Stopped })
				return
			case <-time.After(3 * time.Second):
			}
			status2, raw2, err2 := AgyStatus(ctx, s.agyPath)
			if startErr == nil && strings.Contains(strings.ToLower(out), "daemon started") && !agyRunning(status2) {
				// On Windows the status seen from a non-elevated process can
				// stay "not registered" although the daemon is online. Trust
				// agy's own "started" and stop starting it again.
				trustStart = true
				logLine("agy reported the daemon as started; its status (%s) is not trusted on this machine", firstNonEmpty(status2, "none"))
				continue
			}
			if err2 == nil && agyRunning(status2) {
				logLine("status: running")
				lastLogged = "status: running"
				continue
			}
			failedStarts++
			wait = bo.next()
			needsUser := startErr != nil || failedStarts >= 2
			if needsUser {
				wait = maxBackoff
			}
			s.store.Update(in.Name, func(st *state.Instance) {
				st.Agent = in.Agent
				st.Status = state.Backoff
				st.Restarts++
				st.CheckedAt = time.Now()
				st.LastError = "daemon status: " + firstNonEmpty(status2, raw2, status, raw)
				if startErr != nil {
					st.LastError = firstNonEmpty(out, startErr.Error())
				}
				if needsUser {
					st.Status = state.Error
					st.Hint = "agy did not start its remote-control daemon: use \"Fix in terminal\" to run agy remote-control start and see what it needs (sign-in, permissions). AI Remote Keeper no longer starts it by itself; press Stop then Start to try again"
				}
				st.NextRetryAt = time.Now().Add(wait)
			})
		}
		select {
		case <-ctx.Done():
			s.store.Update(in.Name, func(st *state.Instance) { st.Status = state.Stopped })
			return
		case <-time.After(wait):
		}
	}
}

// AgyStartArgs is the `agy` command line used to start the daemon.
func AgyStartArgs(in config.Instance) []string { return agyStartArgs(in) }

func agyStartArgs(in config.Instance) []string {
	args := []string{"remote-control", "start", "--name", in.Name}
	if in.LoginScoped {
		args = append(args, "--session")
	}
	return args
}

func (s *Supervisor) agyStart(ctx context.Context, in config.Instance) (string, error) {
	cctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(cctx, s.agyPath, agyStartArgs(in)...).CombinedOutput()
	text := strings.TrimSpace(string(out))
	s.logf("%s: agy %s: %s", in.Name, strings.Join(agyStartArgs(in), " "), text)
	return text, err
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func firstNonEmpty(a ...string) string {
	for _, s := range a {
		if s != "" {
			return s
		}
	}
	return ""
}

// AgyRunning reports whether `agy remote-control status` says the daemon
// runs ("running", or "running" followed by details).
func AgyRunning(status string) bool { return agyRunning(status) }

func agyRunning(status string) bool {
	return status == "running" || strings.HasPrefix(status, "running ") || strings.HasPrefix(status, "running(")
}
