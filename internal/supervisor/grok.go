package supervisor

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/lets2009/ai-remote-keeper/internal/config"
	"github.com/lets2009/ai-remote-keeper/internal/proc"
	"github.com/lets2009/ai-remote-keeper/internal/state"
)

// GrokArgs is the Grok Build command that stays connected to grok.com's
// relay: the shared leader process, kept alive after clients disconnect.
func GrokArgs(in config.Instance) []string {
	return append([]string{"agent", "leader", "--no-exit-on-disconnect"}, in.ExtraArgs...)
}

// grokOnce runs the leader once. Fatal means the user has to act (sign in).
func (s *Supervisor) grokOnce(ctx context.Context, in config.Instance) (fatal bool) {
	logw, err := openLog(s.stateDir, in.Name)
	if err != nil {
		s.logf("%s: open log: %v", in.Name, err)
		return true
	}
	defer logw.Close()
	bin, err := s.bin(config.AgentGrok)
	if err != nil {
		s.missingCLI(in.Name, err)
		return true
	}
	home, _ := os.UserHomeDir()
	cmd := exec.Command(bin, GrokArgs(in)...)
	cmd.Dir = home
	cmd.Stdin = nil
	proc.Setup(cmd)
	pr, pw := io.Pipe()
	cmd.Stdout, cmd.Stderr = pw, pw
	s.store.Update(in.Name, func(st *state.Instance) {
		st.Agent = in.Agent
		st.Status = state.Starting
		st.LastError, st.Hint = "", ""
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
	fmt.Fprintf(logw, "%s --- started pid %d: grok %s\n", stamp(), cmd.Process.Pid, strings.Join(GrokArgs(in), " "))

	scanDone := make(chan struct{})
	var fatalSeen bool
	go func() {
		defer close(scanDone)
		sc := bufio.NewScanner(pr)
		sc.Buffer(make([]byte, 64*1024), 1024*1024)
		for sc.Scan() {
			line := strings.TrimSpace(ansiRe.ReplaceAllString(sc.Text(), ""))
			if line == "" {
				continue
			}
			fmt.Fprintf(logw, "%s %s\n", stamp(), line)
			l := strings.ToLower(line)
			s.store.Update(in.Name, func(st *state.Instance) {
				st.LastOutputAt = time.Now()
				switch {
				case strings.Contains(l, "relay is off"):
					// Not signed in: the leader runs but nothing can reach it.
					fatalSeen = true
					st.Status = state.Error
					st.LastError = line
					st.Hint = "grok is not signed in, so the relay is off: run `grok login` once (AI Remote Keeper never handles your login), then press Stop and Start"
				case strings.Contains(l, "relay") && (strings.Contains(l, "connected") || strings.Contains(l, "ready")):
					st.Status = state.Connected
					st.LastError, st.Hint = "", ""
				case strings.Contains(l, "leader listening"):
					if st.Status != state.Error {
						st.Status = state.Running
					}
				}
			})
		}
	}()
	waitErr := make(chan error, 1)
	go func() { waitErr <- cmd.Wait(); pw.Close() }()
	var err2 error
	select {
	case err2 = <-waitErr:
	case <-ctx.Done():
		proc.Stop(cmd.Process.Pid, waitErr)
		err2 = ctx.Err()
	}
	<-scanDone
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
