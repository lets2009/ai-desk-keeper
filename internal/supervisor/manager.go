package supervisor

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"

	"github.com/lets2009/ai-remote-keeper/internal/config"
	"github.com/lets2009/ai-remote-keeper/internal/state"
)

// Manager starts and stops instances one by one. The desktop app uses it
// directly; `remotekeeper run` uses it through Supervisor.Run.
type Manager struct {
	s       *Supervisor
	mu      sync.Mutex
	running map[string]*handle
	unlock  func()
}

type handle struct {
	cancel context.CancelFunc
	done   chan struct{}
}

// NewManager takes the state-dir lock. It fails if another supervisor
// (for example the `remotekeeper run` service) already holds it.
func NewManager(stateDir string, logger *log.Logger) (*Manager, error) {
	if err := os.MkdirAll(filepath.Join(stateDir, "logs"), 0o700); err != nil {
		return nil, err
	}
	unlock, err := lockDir(stateDir)
	if err != nil {
		return nil, err
	}
	s := &Supervisor{stateDir: stateDir, logger: logger, store: state.NewStore(stateDir)}
	return &Manager{s: s, running: map[string]*handle{}, unlock: unlock}, nil
}

// SetConfig replaces the configuration used for paths and new starts.
// Running instances keep running with the settings they started with.
func (m *Manager) SetConfig(cfg *config.Config) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.s.setConfig(cfg)
	for _, in := range cfg.Instances {
		in := in
		m.s.store.Update(in.Name, func(st *state.Instance) {
			st.Agent, st.Dir = in.Agent, in.Dir
			if st.Status == "" || (in.Disabled && m.running[in.Name] == nil) {
				st.Status = state.Stopped
				if in.Disabled {
					st.Status = state.Disabled
				}
			}
		})
	}
}

// OnNeedsUser sets the function told (once) when an instance reaches a
// problem that only the user can fix. Retries go on meanwhile.
func (m *Manager) OnNeedsUser(fn func(name, hint string)) { m.s.store.OnNeedsUser(fn) }

// Forget removes an instance from the state (after it was deleted).
func (m *Manager) Forget(name string) {
	m.Stop(name)
	m.s.store.Remove(name)
}

// Start runs the named instance in the background. Starting a running
// instance is a no-op.
func (m *Manager) Start(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.running[name] != nil {
		return nil
	}
	if m.s.cfg == nil {
		return fmt.Errorf("no configuration loaded")
	}
	var in *config.Instance
	for i := range m.s.cfg.Instances {
		if m.s.cfg.Instances[i].Name == name {
			in = &m.s.cfg.Instances[i]
		}
	}
	if in == nil {
		return fmt.Errorf("unknown instance %q", name)
	}
	// A missing CLI is not a reason to give up: the runner keeps looking
	// for it and starts it once it is installed.
	resolveErr := m.s.resolve(in.Agent)
	ctx, cancel := context.WithCancel(context.Background())
	h := &handle{cancel: cancel, done: make(chan struct{})}
	m.running[name] = h
	inst := *in
	m.s.store.Update(name, func(st *state.Instance) {
		st.Agent, st.Dir = inst.Agent, inst.Dir
		st.Status = state.Starting
		st.LastError, st.Hint = "", ""
	})
	if resolveErr != nil {
		m.s.missingCLI(name, resolveErr)
	}
	go func() {
		defer close(h.done)
		m.s.runInstance(ctx, inst)
		m.mu.Lock()
		if m.running[inst.Name] == h {
			delete(m.running, inst.Name)
		}
		m.mu.Unlock()
	}()
	m.s.logf("%s: supervising (%s)", inst.Name, inst.Agent)
	return nil
}

// Stop stops the named instance and waits for it to exit.
func (m *Manager) Stop(name string) {
	m.mu.Lock()
	h := m.running[name]
	m.mu.Unlock()
	if h == nil {
		return
	}
	h.cancel()
	<-h.done
}

// StopAll stops every running instance.
func (m *Manager) StopAll() {
	m.mu.Lock()
	names := make([]string, 0, len(m.running))
	for n := range m.running {
		names = append(names, n)
	}
	m.mu.Unlock()
	var wg sync.WaitGroup
	for _, n := range names {
		wg.Add(1)
		go func(n string) { defer wg.Done(); m.Stop(n) }(n)
	}
	wg.Wait()
}

// IsRunning reports whether the instance is being supervised.
func (m *Manager) IsRunning(name string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.running[name] != nil
}

// Snapshot returns a copy of the current state.
func (m *Manager) Snapshot() state.File { return m.s.store.Snapshot() }

// Close stops everything and releases the lock.
func (m *Manager) Close() {
	m.StopAll()
	if m.unlock != nil {
		m.unlock()
		m.unlock = nil
	}
}

// resolve finds the binary for an agent once per configuration.
func (s *Supervisor) resolve(agent string) error {
	s.pathMu.Lock()
	defer s.pathMu.Unlock()
	if s.cfg == nil {
		s.cfg = &config.Config{}
	}
	var err error
	switch agent {
	case config.AgentClaude:
		if s.claudePath == "" {
			s.claudePath, err = ResolveBinary(s.cfg.ClaudePath, "claude")
		}
	case config.AgentCopilot:
		if s.copilotPath == "" {
			s.copilotPath, err = ResolveBinary(s.cfg.CopilotPath, "copilot")
		}
	case config.AgentAgy:
		if s.agyPath == "" {
			s.agyPath, err = ResolveBinary(s.cfg.AgyPath, "agy")
		}
	case config.AgentCodex:
		if s.codexPath == "" {
			s.codexPath, err = ResolveBinary(s.cfg.CodexPath, "codex")
		}
	case config.AgentGrok:
		if s.grokPath == "" {
			s.grokPath, err = ResolveBinary(s.cfg.GrokPath, "grok")
		}
	}
	return err
}

func (s *Supervisor) runInstance(ctx context.Context, in config.Instance) {
	switch in.Agent {
	case config.AgentClaude:
		s.runClaude(ctx, in)
	case config.AgentAgy:
		s.runAgy(ctx, in)
	case config.AgentCopilot:
		s.loop(ctx, in, s.copilotOnce)
	case config.AgentCodex:
		s.runCodex(ctx, in)
	case config.AgentGrok:
		s.loop(ctx, in, s.grokOnce)
	}
}
