//go:build !windows

package supervisor

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/creack/pty"

	"github.com/lets2009/ai-remote-keeper/internal/config"
	"github.com/lets2009/ai-remote-keeper/internal/proc"
	"github.com/lets2009/ai-remote-keeper/internal/state"
)

// copilotOnce runs the Copilot CLI once inside a pseudo-terminal.
func (s *Supervisor) copilotOnce(ctx context.Context, in config.Instance) (fatal bool) {
	if fi, err := os.Stat(in.Dir); err != nil || !fi.IsDir() {
		s.store.Update(in.Name, func(st *state.Instance) {
			st.LastError = "dir not found: " + in.Dir
			st.Hint = "create the folder or fix `dir` in the config"
		})
		return true
	}
	bin, err := s.bin(config.AgentCopilot)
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

	cmd := exec.Command(bin, in.ExtraArgs...)
	cmd.Dir = in.Dir
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")
	s.store.Update(in.Name, func(st *state.Instance) {
		st.Agent, st.Dir = in.Agent, in.Dir
		st.Status = state.Starting
		st.LastError, st.Hint = "", ""
		st.NextRetryAt = time.Time{}
	})
	tty, err := pty.StartWithSize(cmd, &pty.Winsize{Rows: 50, Cols: 160})
	if err != nil {
		s.store.Update(in.Name, func(st *state.Instance) { st.LastError = err.Error() })
		return true
	}
	defer tty.Close()
	pid := cmd.Process.Pid
	s.store.Update(in.Name, func(st *state.Instance) {
		st.PID = pid
		st.StartedAt = time.Now()
		st.Status = state.Running
	})
	fmt.Fprintf(logw, "%s --- started pid %d: copilot %s (pseudo-terminal)\n", stamp(), pid, strings.Join(in.ExtraArgs, " "))

	problems := make(chan *copilotProblem, 1)
	go func() {
		var screen copilotScreen
		buf := make([]byte, 32*1024)
		for {
			n, err := tty.Read(buf)
			if n > 0 {
				s.store.Update(in.Name, func(st *state.Instance) { st.LastOutputAt = time.Now() })
				if p, _ := screen.feed(buf[:n]); p != nil {
					select {
					case problems <- p:
					default:
					}
				}
			}
			if err != nil {
				return
			}
		}
	}()

	waitErr := make(chan error, 1)
	go func() { waitErr <- cmd.Wait() }()

	var exit string
	select {
	case err := <-waitErr:
		exit = "exited"
		if err != nil {
			exit = err.Error()
		}
	case p := <-problems:
		hint := p.hint
		if strings.Contains(hint, "%s") {
			hint = fmt.Sprintf(hint, in.Dir)
		}
		fmt.Fprintf(logw, "%s problem: %s\n", stamp(), p.match)
		s.store.Update(in.Name, func(st *state.Instance) {
			st.LastError = "copilot: " + p.match
			st.Hint = hint
		})
		proc.Stop(pid, waitErr)
		exit = "stopped by remotekeeper (needs your action)"
		fatal = true
	case <-ctx.Done():
		proc.Stop(pid, waitErr)
		exit = ctx.Err().Error()
	}
	fmt.Fprintf(logw, "%s --- %s\n", stamp(), exit)
	s.store.Update(in.Name, func(st *state.Instance) {
		st.LastExit = time.Now().Format(time.RFC3339) + " " + exit
		if ctx.Err() == nil {
			st.Restarts++
		}
	})
	return fatal
}
