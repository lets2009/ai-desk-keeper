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
	"sync"
	"time"

	"github.com/lets2009/ai-remote-keeper/internal/config"
	"github.com/lets2009/ai-remote-keeper/internal/notify"
	"github.com/lets2009/ai-remote-keeper/internal/proc"
	"github.com/lets2009/ai-remote-keeper/internal/state"
)

const (
	minBackoff   = 5 * time.Second
	maxBackoff   = 5 * time.Minute
	healthyAfter = 10 * time.Minute
	maxLogBytes  = 10 << 20

	// repairAfter is how long an instance that needs the user waits before
	// remotekeeper tries to fix it again by itself (stop and start).
	repairAfter = 15 * time.Minute
	// stuckAfter is how long a host may stay unconnected before it is
	// restarted.
	stuckAfter = 15 * time.Minute
	// wakeGrace is how long a host may stay unconnected after the computer
	// wakes from sleep before it is restarted (instead of stuckAfter).
	wakeGrace = 90 * time.Second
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
	pathMu      sync.Mutex // guards cfg and the paths above
	logger      *log.Logger
	stuckAfter  time.Duration // 0 means the default (tests set it shorter)
	repairWait  time.Duration // 0 means repairAfter (tests set it shorter)
	wakeWait    time.Duration // 0 means wakeGrace (tests set it shorter)
}

func (s *Supervisor) wakeLimit() time.Duration {
	if s.wakeWait > 0 {
		return s.wakeWait
	}
	return wakeGrace
}

func (s *Supervisor) repairLimit() time.Duration {
	if s.repairWait > 0 {
		return s.repairWait
	}
	return repairAfter
}

func (s *Supervisor) stuckLimit() time.Duration {
	if s.stuckAfter > 0 {
		return s.stuckAfter
	}
	return stuckAfter
}

// setConfig replaces the configuration and forgets the resolved paths, so
// each agent's path is looked up again (it may have been changed).
func (s *Supervisor) setConfig(cfg *config.Config) {
	s.pathMu.Lock()
	defer s.pathMu.Unlock()
	s.cfg = cfg
	s.claudePath, s.copilotPath, s.agyPath, s.codexPath, s.grokPath = "", "", "", "", ""
}

// bin returns the agent's executable, looking it up again when it is not
// known (after a settings change, or when it was installed later). Runners
// call it on every start, so a CLI that moved or was installed after the
// keeper started is found without a restart.
func (s *Supervisor) bin(agent string) (string, error) {
	if err := s.resolve(agent); err != nil {
		return "", err
	}
	s.pathMu.Lock()
	defer s.pathMu.Unlock()
	switch agent {
	case config.AgentClaude:
		return s.claudePath, nil
	case config.AgentCopilot:
		return s.copilotPath, nil
	case config.AgentAgy:
		return s.agyPath, nil
	case config.AgentCodex:
		return s.codexPath, nil
	case config.AgentGrok:
		return s.grokPath, nil
	}
	return "", fmt.Errorf("unknown agent %q", agent)
}

// missingCLI records that the agent's CLI cannot be found; the runner keeps
// looking (every few minutes) and goes on by itself once it appears.
func (s *Supervisor) missingCLI(name string, err error) {
	s.store.Update(name, func(st *state.Instance) {
		st.Status = state.Error
		st.LastError = err.Error()
		st.Hint = "install the CLI or choose its location in the settings; remotekeeper keeps looking and starts it when it appears"
		st.NextRetryAt = time.Now().Add(maxBackoff)
	})
}

// New prepares `remotekeeper run`. It resolves agent binaries up front so a
// missing CLI is reported clearly instead of as a restart loop.
func New(cfg *config.Config, stateDir string, logger *log.Logger) (*Supervisor, error) {
	s := &Supervisor{cfg: cfg, stateDir: stateDir, logger: logger}
	for _, in := range cfg.Instances {
		if !in.Disabled {
			if err := s.resolve(in.Agent); err != nil {
				// Not fatal: the instance keeps looking for its CLI.
				s.logf("%s: %v", in.Name, err)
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
	m.OnNeedsUser(func(name, hint string) {
		s.logf("%s needs you: %s", name, hint)
		_ = notify.Send("AI Remote Keeper: "+name+" needs you", hint)
	})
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
	l := &rotLog{path: LogPath(stateDir, name), max: maxLogBytes}
	if err := l.open(); err != nil {
		return nil, err
	}
	return l, nil
}

// rotLog is an append-only log that moves itself to <name>.1 once it grows
// past max, also while the host keeps running (a host can run for weeks).
type rotLog struct {
	mu   sync.Mutex
	path string
	max  int64
	f    *os.File
	size int64
}

func (l *rotLog) open() error {
	if fi, err := os.Stat(l.path); err == nil && fi.Size() > l.max {
		_ = os.Rename(l.path, l.path+".1")
	}
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	l.f, l.size = f, 0
	if fi, err := f.Stat(); err == nil {
		l.size = fi.Size()
	}
	return nil
}

func (l *rotLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.f == nil {
		return 0, os.ErrClosed
	}
	if l.size > l.max {
		l.f.Close()
		_ = os.Rename(l.path, l.path+".1")
		if err := l.open(); err != nil {
			l.f = nil
			return 0, err
		}
	}
	n, err := l.f.Write(p)
	l.size += int64(n)
	return n, err
}

func (l *rotLog) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.f == nil {
		return nil
	}
	err := l.f.Close()
	l.f = nil
	return err
}

// lineFilter drops lines the host already printed a moment ago. The Claude
// host redraws its whole status screen every second; without this the log
// grew by about 50 MB a day with the same few lines.
type lineFilter struct {
	seen  map[string]time.Time
	quiet time.Duration
	now   func() time.Time
}

func newLineFilter(quiet time.Duration) *lineFilter {
	return &lineFilter{seen: map[string]time.Time{}, quiet: quiet, now: time.Now}
}

// fresh reports whether line should be written now.
func (f *lineFilter) fresh(line string) bool {
	now := f.now()
	if t, ok := f.seen[line]; ok && now.Sub(t) < f.quiet {
		return false
	}
	if len(f.seen) > 2000 {
		for k, t := range f.seen {
			if now.Sub(t) >= f.quiet {
				delete(f.seen, k)
			}
		}
	}
	f.seen[line] = now
	return true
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
