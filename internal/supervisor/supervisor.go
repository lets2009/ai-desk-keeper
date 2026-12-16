// Package supervisor keeps Remote Control hosts alive.
package supervisor

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/lets2009/ai-remote-keeper/internal/config"
	"github.com/lets2009/ai-remote-keeper/internal/proc"
	"github.com/lets2009/ai-remote-keeper/internal/state"
)

const (
	minBackoff   = 5 * time.Second
	maxBackoff   = 5 * time.Minute
	healthyAfter = 10 * time.Minute
	maxLogBytes  = 10 << 20
)

// Supervisor holds what the per-agent runners need.
type Supervisor struct {
	cfg         *config.Config
	stateDir    string
	store       *state.Store
	claudePath  string
	agyPath     string
	copilotPath string
	codexPath   string
	grokPath    string
	logger      *log.Logger
}

// New prepares `remotekeeper run`. It resolves agent binaries up front so a
// missing CLI is reported clearly instead of as a restart loop.
func New(cfg *config.Config, stateDir string, logger *log.Logger) (*Supervisor, error) {
	s := &Supervisor{cfg: cfg, stateDir: stateDir, logger: logger}
	for _, in := range cfg.Instances {
		if !in.Disabled {
			if err := s.resolve(in.Agent); err != nil {
				return nil, err
			}
		}
	}
	return s, nil
}

// ResolveBinary returns the configured path or looks the name up in PATH.
func ResolveBinary(configured, name string) (string, error) {
	if configured != "" {
		p := config.ExpandHome(configured)
		if _, err := os.Stat(p); err != nil {
			return "", fmt.Errorf("%s_path %s: %w", name, p, err)
		}
		return p, nil
	}
	if p, err := exec.LookPath(name); err == nil {
		return p, nil
	}
	// Apps started from a launcher can have a short PATH: also look in the
	// places these CLIs are usually installed.
	for _, d := range commonBinDirs() {
		for _, ext := range binExts() {
			p := filepath.Join(d, name+ext)
			if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
				return p, nil
			}
		}
	}
	return "", fmt.Errorf("`%s` not found in PATH (set %s_path in the config, or choose its location in the app)", name, name)
}

func binExts() []string {
	if runtime.GOOS == "windows" {
		return []string{".exe", ".cmd", ".bat"}
	}
	return []string{""}
}

// commonBinDirs lists usual install folders of the agent CLIs.
func commonBinDirs() []string {
	home := config.ExpandHome("~")
	dirs := []string{
		filepath.Join(home, ".local", "bin"),
		filepath.Join(home, ".grok", "bin"),
		filepath.Join(home, ".codex", "bin"),
		filepath.Join(home, ".npm-global", "bin"),
		filepath.Join(home, ".nodebrew", "current", "bin"),
		filepath.Join(home, ".antigravity", "bin"),
		filepath.Join(home, "bin"),
	}
	if runtime.GOOS == "windows" {
		for _, e := range []string{"APPDATA", "LOCALAPPDATA"} {
			if v := os.Getenv(e); v != "" {
				dirs = append(dirs, filepath.Join(v, "npm"), filepath.Join(v, "Programs", "Antigravity", "bin"),
					filepath.Join(v, "Programs", "agy"), filepath.Join(v, "agy", "bin"), filepath.Join(v, "Microsoft", "WindowsApps"))
			}
		}
	} else {
		dirs = append(dirs, "/opt/homebrew/bin", "/usr/local/bin", "/snap/bin")
	}
	return dirs
}

// Run starts every enabled instance and blocks until ctx is cancelled and
// all instances have stopped.
func (s *Supervisor) Run(ctx context.Context) error {
	m, err := NewManager(s.stateDir, s.logger)
	if err != nil {
		return err
	}
	defer m.Close()
	m.SetConfig(s.cfg)
	for _, in := range s.cfg.Instances {
		if !in.Disabled {
			if err := m.Start(in.Name); err != nil {
				s.logf("%s: %v", in.Name, err)
			}
		}
	}
	<-ctx.Done()
	m.StopAll()
	s.logf("all instances stopped")
	return nil
}

// loop runs once() again and again until ctx ends, waiting longer after
// quick failures and much longer after failures the user has to fix.
func (s *Supervisor) loop(ctx context.Context, in config.Instance, once func(context.Context, config.Instance) bool) {
	bo := newBackoff()
	for {
		started := time.Now()
		fatal := once(ctx, in)
		if ctx.Err() != nil {
			s.store.Update(in.Name, func(st *state.Instance) {
				st.Status = state.Stopped
				st.PID = 0
			})
			return
		}
		if time.Since(started) > healthyAfter {
			bo.reset()
		}
		wait := bo.next()
		if fatal {
			wait = maxBackoff
		}
		s.store.Update(in.Name, func(st *state.Instance) {
			st.Status = state.Backoff
			if fatal {
				st.Status = state.Error
			}
			st.PID = 0
			st.Capacity = ""
			st.NextRetryAt = time.Now().Add(wait)
		})
		s.logf("%s: restarting in %s", in.Name, wait.Round(time.Second))
		select {
		case <-ctx.Done():
			s.store.Update(in.Name, func(st *state.Instance) { st.Status = state.Stopped })
			return
		case <-time.After(wait):
		}
	}
}

func (s *Supervisor) logf(format string, a ...any) {
	if s.logger != nil {
		s.logger.Printf(format, a...)
	}
}

// lockDir prevents two supervisors from running with the same state dir.
func lockDir(dir string) (func(), error) {
	return proc.Lock(filepath.Join(dir, "supervisor.lock"))
}

// LogPath is where an instance's cleaned output goes.
func LogPath(stateDir, name string) string {
	return filepath.Join(stateDir, "logs", name+".log")
}

func openLog(stateDir, name string) (io.WriteCloser, error) {
	p := LogPath(stateDir, name)
	if fi, err := os.Stat(p); err == nil && fi.Size() > maxLogBytes {
		_ = os.Rename(p, p+".1")
	}
	return os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
}

func stamp() string { return time.Now().Format("2006-01-02 15:04:05") }

type backoff struct{ cur time.Duration }

func newBackoff() *backoff { return &backoff{} }
func (b *backoff) reset()  { b.cur = 0 }
func (b *backoff) next() time.Duration {
	if b.cur == 0 {
		b.cur = minBackoff
	} else {
		b.cur *= 2
		if b.cur > maxBackoff {
			b.cur = maxBackoff
		}
	}
	return b.cur
}
