package supervisor

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/lets2009/ai-remote-keeper/internal/config"
	"github.com/lets2009/ai-remote-keeper/internal/state"
)

const codexPollInterval = time.Minute

// CodexResult is what `codex remote-control start --json` prints.
type CodexResult struct {
	Mode       string `json:"mode"`
	Status     string `json:"status"` // "connected" when the phone can reach it
	ServerName string `json:"serverName"`
	TimedOut   bool   `json:"timedOut"`
	Daemon     struct {
		Status string `json:"status"` // started | alreadyRunning ...
	} `json:"daemon"`
}

// ParseCodexResult finds the JSON object in the command output (other
// lines, such as update notices, may come before it).
func ParseCodexResult(out string) (CodexResult, bool) {
	var r CodexResult
	lines := strings.Split(strings.TrimSpace(out), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		l := strings.TrimSpace(lines[i])
		if strings.HasPrefix(l, "{") && json.Unmarshal([]byte(l), &r) == nil && r.Status != "" {
			return r, true
		}
	}
	return r, false
}

// CodexStart runs `codex remote-control start --json`. It is safe to call
// again and again: when the daemon already runs it only reports its state.
func CodexStart(ctx context.Context, bin string) (CodexResult, string, error) {
	cctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(cctx, bin, "remote-control", "start", "--json").CombinedOutput()
	raw := strings.TrimSpace(string(out))
	r, ok := ParseCodexResult(raw)
	if !ok && err == nil {
		err = fmt.Errorf("could not read codex's answer")
	}
	return r, raw, err
}

// runCodex keeps the Codex app-server daemon (remote control enabled)
// running. Codex manages the daemon itself, so only start is called; it is
// not stopped when the keeper stops.
func (s *Supervisor) runCodex(ctx context.Context, in config.Instance) {
	bo := newBackoff()
	lastLogged := ""
	logLine := func(format string, a ...any) {
		if w, err := openLog(s.stateDir, in.Name); err == nil {
			fmt.Fprintf(w, "%s %s\n", stamp(), fmt.Sprintf(format, a...))
			w.Close()
		}
	}
	for {
		wait := codexPollInterval
		res, raw, err := CodexStart(ctx, s.codexPath)
		if ctx.Err() != nil {
			s.store.Update(in.Name, func(st *state.Instance) { st.Status = state.Stopped })
			return
		}
		line := "status: " + firstNonEmpty(res.Status, raw, errString(err))
		if line != lastLogged {
			logLine("%s (daemon %s)", line, firstNonEmpty(res.Daemon.Status, "?"))
			lastLogged = line
		}
		if err == nil && res.Status == "connected" {
			bo.reset()
			s.store.Update(in.Name, func(st *state.Instance) {
				st.Agent = in.Agent
				st.Status = state.Connected
				st.LastError, st.Hint = "", ""
				st.CheckedAt = time.Now()
				st.NextRetryAt = time.Time{}
			})
		} else {
			wait = bo.next()
			s.store.Update(in.Name, func(st *state.Instance) {
				st.Agent = in.Agent
				st.Status = state.Backoff
				st.Restarts++
				st.CheckedAt = time.Now()
				st.LastError = "codex remote-control: " + firstNonEmpty(res.Status, raw, errString(err))
				st.Hint = "codex remote-control is not connected: pair once from the ChatGPT desktop app (Codex) and sign in with `codex login`; AI Remote Keeper never handles your login"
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

// CodexStartArgs is the command line used to start the daemon.
func CodexStartArgs() []string { return []string{"remote-control", "start"} }
