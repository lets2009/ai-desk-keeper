package supervisor

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/lets2009/ai-remote-keeper/internal/config"
	"github.com/lets2009/ai-remote-keeper/internal/proc"
	"github.com/lets2009/ai-remote-keeper/internal/state"
)

var (
	ansiRe = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)
	// oscRe removes terminal hyperlinks (ESC ] 8 ;; url ESC \ or BEL).
	oscRe      = regexp.MustCompile(`\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)`)
	capacityRe = regexp.MustCompile(`Capacity:\s*(\d+)\s*/\s*(\d+)`)
	sessionRe  = regexp.MustCompile(`https://claude\.ai/code/[A-Za-z0-9_/-]+`)
	// signInLostRe matches what Claude Code prints when its claude.ai sign-in
	// has expired or was revoked (wording taken from Claude Code 2.1). These
	// lines do not start with "Error:", and the host keeps running without a
	// connection, so they are checked on their own.
	signInLostRe = regexp.MustCompile(`(?i)login expired|sign-in on this machine has expired|oauth (?:access )?token (?:has )?(?:expired|revoked)|failed to authenticate|please run /login|run /login|not logged in|log in again|invalid api key|(?:auth\w*|sign-?in|log ?in)\W{0,3}(?:timed out|timeout)`)
)

// logQuiet is how long a line the host printed is not written again.
const logQuiet = 30 * time.Minute

const signInHint = "sign in to Claude Code: run `claude` and use /login (remotekeeper never handles your login)"

// fatalHint recognises errors that restarting will not fix by itself.
func fatalHint(line, dir string) string {
	l := strings.ToLower(line)
	switch {
	case strings.Contains(l, "not trusted"):
		return fmt.Sprintf("run `claude` once in %s and accept the workspace trust dialog", dir)
	case strings.Contains(l, "logged in"), strings.Contains(l, "log in"),
		strings.Contains(l, "/login"), strings.Contains(l, "authentication"),
		strings.Contains(l, "sign in"), strings.Contains(l, "signed in"):
		return signInHint
	case strings.Contains(l, "folder_taken"), strings.Contains(l, "already"):
		return "another Remote Control host is already registered for this folder"
	}
	return ""
}

// ClaudeArgs builds the `claude remote-control` command line for an instance.
func ClaudeArgs(in config.Instance) []string {
	args := []string{"remote-control", "--name", in.Name, "--spawn=" + in.Spawn}
	if in.Capacity > 0 {
		args = append(args, "--capacity="+strconv.Itoa(in.Capacity))
	}
	if in.PermissionMode != "" {
		args = append(args, "--permission-mode", in.PermissionMode)
	}
	return append(args, in.ExtraArgs...)
}

// runClaude keeps one `claude remote-control` process alive until ctx ends.
func (s *Supervisor) runClaude(ctx context.Context, in config.Instance) {
	s.loop(ctx, in, s.claudeOnce)
}

// claudeOnce runs the process once. It reports whether the failure looked
// fatal (needs the user to act), so the caller can slow down retries.
func (s *Supervisor) claudeOnce(ctx context.Context, in config.Instance) (fatal bool) {
	if fi, err := os.Stat(in.Dir); err != nil || !fi.IsDir() {
		s.store.Update(in.Name, func(st *state.Instance) {
			st.LastError = "dir not found: " + in.Dir
			st.Hint = "create the folder or fix `dir` in the config"
		})
		return true
	}
	bin, err := s.bin(config.AgentClaude)
	if err != nil {
		s.missingCLI(in.Name, err)
		return true
	}
	logw, err := openLog(s.stateDir, in.Name)
	if err != nil {
		s.logf("%s: open log: %v", in.Name, err)
		return true
	}
	defer logw.Close()

	cmd := exec.Command(bin, ClaudeArgs(in)...)
	cmd.Dir = in.Dir
	cmd.Stdin = nil // /dev/null
	proc.Setup(cmd)
	pr, pw := io.Pipe()
	cmd.Stdout = pw
	cmd.Stderr = pw

	s.store.Update(in.Name, func(st *state.Instance) {
		st.Agent, st.Dir = in.Agent, in.Dir
		st.Status = state.Starting
		st.LastError, st.Hint, st.SessionURL, st.Capacity = "", "", "", ""
		st.NextRetryAt = time.Time{}
	})
	if err := cmd.Start(); err != nil {
		pw.Close()
		s.store.Update(in.Name, func(st *state.Instance) { st.LastError = err.Error() })
		return true
	}
	s.store.Update(in.Name, func(st *state.Instance) {
		st.PID = cmd.Process.Pid
		st.StartedAt = time.Now()
	})
	fmt.Fprintf(logw, "%s --- started pid %d: claude %s\n", stamp(), cmd.Process.Pid, strings.Join(ClaudeArgs(in), " "))

	scanDone := make(chan struct{})
	var fatalSeen bool
	// signInLost is closed when the host says its sign-in has expired: it
	// will not reconnect by itself, so stop it and wait for the user.
	signInLost := make(chan struct{})
	var lostOnce sync.Once
	onSignInLost := func() { lostOnce.Do(func() { close(signInLost) }) }
	// unconnectedSince is when the host last lost (or never had) its
	// connection; 0 while connected.
	var unconnectedSince atomic.Int64
	unconnectedSince.Store(time.Now().UnixNano())
	go func() {
		defer close(scanDone)
		fatalSeen = s.scanClaude(pr, logw, in, &unconnectedSince, onSignInLost)
	}()

	waitErr := make(chan error, 1)
	go func() { waitErr <- cmd.Wait(); pw.Close() }()

	stuck := make(chan struct{})
	var stuckWhy string // set before stuck is closed
	watchDone := make(chan struct{})
	defer close(watchDone)
	go func() {
		every := time.Minute
		if half := s.stuckLimit() / 2; half < every {
			every = half
		}
		t := time.NewTicker(every)
		defer t.Stop()
		prev := time.Now().Round(0) // wall clock: it jumps over a sleep
		var wokeAt time.Time
		for {
			select {
			case <-watchDone:
				return
			case <-t.C:
				now := time.Now().Round(0)
				if slept(prev, now, every) {
					wokeAt = now
					fmt.Fprintf(logw, "%s --- the computer woke from sleep (%s asleep)\n", stamp(), now.Sub(prev).Round(time.Minute))
				}
				prev = now
				since := unconnectedSince.Load()
				if since == 0 {
					wokeAt = time.Time{} // connected again by itself
					continue
				}
				if time.Since(time.Unix(0, since)) > s.stuckLimit() {
					stuckWhy = fmt.Sprintf("not connected for %s", s.stuckLimit())
					close(stuck)
					return
				}
				if !wokeAt.IsZero() && now.Sub(wokeAt) >= s.wakeLimit() {
					stuckWhy = fmt.Sprintf("not connected %s after the computer woke", s.wakeLimit())
					close(stuck)
					return
				}
			}
		}
	}()

	var err2 error
	select {
	case err2 = <-waitErr:
	case <-signInLost:
		fmt.Fprintf(logw, "%s --- the Claude sign-in has expired: stopping until you sign in again\n", stamp())
		proc.Stop(cmd.Process.Pid, waitErr)
		err2 = fmt.Errorf("stopped: the Claude sign-in has expired")
	case <-stuck:
		fmt.Fprintf(logw, "%s --- %s: restarting\n", stamp(), stuckWhy)
		proc.Stop(cmd.Process.Pid, waitErr)
		err2 = fmt.Errorf("restarted by remotekeeper: %s", stuckWhy)
	case <-ctx.Done():
		proc.Stop(cmd.Process.Pid, waitErr)
		err2 = ctx.Err()
	}
	<-scanDone
	select {
	case <-signInLost:
		fatalSeen = true
	default:
		select {
		case <-stuck:
			fatalSeen = false // a stuck host is restarted quickly, not left to the user
		default:
		}
	}

	exit := "exited"
	if err2 != nil {
		exit = err2.Error()
	}
	fmt.Fprintf(logw, "%s --- %s\n", stamp(), exit)
	s.store.Update(in.Name, func(st *state.Instance) {
		st.LastExit = time.Now().Format(time.RFC3339) + " " + exit
		if ctx.Err() == nil {
			st.Restarts++
		}
	})
	return fatalSeen
}

// scanClaude reads the TUI output, writes a cleaned log and updates state.
func (s *Supervisor) scanClaude(r io.Reader, logw io.Writer, in config.Instance, unconnectedSince *atomic.Int64, onSignInLost func()) (fatal bool) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	lines := newLineFilter(logQuiet)
	status := ""
	for sc.Scan() {
		raw := strings.TrimSpace(ansiRe.ReplaceAllString(sc.Text(), ""))
		// Session lines are links: the URL is inside the hyperlink, the
		// visible text is the session's title.
		session := sessionRe.FindString(raw)
		line := strings.TrimSpace(oscRe.ReplaceAllString(raw, ""))
		if session != "" {
			line = session + " " + line
		}
		if line == "" {
			continue
		}
		if lines.fresh(line) {
			fmt.Fprintf(logw, "%s %s\n", stamp(), line)
		}
		hint := fatalHint(line, in.Dir)
		isErr := strings.HasPrefix(line, "Error:") || strings.HasPrefix(strings.ToLower(line), "error")
		// A session's title is the user's words: never read it as an error.
		signInLost := session == "" && signInLostRe.MatchString(line)
		if signInLost {
			hint, isErr = signInHint, true
		}
		if hint != "" && isErr {
			fatal = true
		}
		next := ""
		switch {
		case strings.Contains(line, "Connected"):
			next = "connected"
		case strings.Contains(line, "Reconnecting"), strings.Contains(line, "Connecting"):
			next = "connecting"
		}
		if next != "" && next != status {
			if status != "" {
				fmt.Fprintf(logw, "%s --- %s\n", stamp(), next)
			}
			status = next
		}
		s.store.Update(in.Name, func(st *state.Instance) {
			st.LastOutputAt = time.Now()
			switch next {
			case "connected":
				st.Status = state.Connected
				unconnectedSince.Store(0)
			case "connecting":
				st.Status = state.Connecting
				unconnectedSince.CompareAndSwap(0, time.Now().UnixNano())
			}
			if m := capacityRe.FindStringSubmatch(line); m != nil {
				st.Capacity = m[1] + "/" + m[2]
			}
			if session != "" {
				st.SessionURL = session
			}
			if isErr {
				st.LastError = line
				if hint != "" {
					st.Hint = hint
				}
			}
		})
		if signInLost && onSignInLost != nil {
			onSignInLost()
		}
	}
	return fatal
}

// slept reports whether the gap between two ticks of a ticker that fires
// every `every` (measured on the wall clock) means the computer was asleep.
func slept(prev, now time.Time, every time.Duration) bool {
	gap := now.Sub(prev)
	return gap > 3*every && gap > 2*time.Minute
}
