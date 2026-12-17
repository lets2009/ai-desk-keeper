//go:build !windows

package supervisor

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lets2009/ai-remote-keeper/internal/config"
	"github.com/lets2009/ai-remote-keeper/internal/state"
)

func writeScript(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
}

func newTestSupervisor(t *testing.T, cfg *config.Config) (*Supervisor, string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "logs"), 0o700); err != nil {
		t.Fatal(err)
	}
	s := &Supervisor{stateDir: dir, store: state.NewStore(dir)}
	s.setConfig(cfg)
	return s, dir
}

// A settings change forgets the resolved paths. A running agy watcher must
// look its CLI up again instead of running an empty command
// ("exec: no command"), which used to stop it for good.
func TestAgyFindsCLIAgainAfterSettingsChange(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "agy")
	writeScript(t, bin, "#!/bin/sh\necho 'Daemon status: running'\n")
	cfg := &config.Config{AgyPath: bin}
	s, dir := newTestSupervisor(t, cfg)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { s.runAgy(ctx, config.Instance{Name: "ag", Agent: config.AgentAgy}); close(done) }()
	for i := 0; i < 20; i++ {
		s.setConfig(cfg) // the app saving its settings
		time.Sleep(10 * time.Millisecond)
	}
	if p, err := s.bin(config.AgentAgy); err != nil || p != bin {
		t.Fatalf("bin = %q, %v", p, err)
	}
	time.Sleep(200 * time.Millisecond)
	cancel()
	<-done
	log, _ := os.ReadFile(LogPath(dir, "ag"))
	if strings.Contains(string(log), "no command") {
		t.Fatalf("ran an empty command:\n%s", log)
	}
}

// After two starts that never reach "running", agy is not started again
// at once; after the repair wait it is stopped and started by itself.
func TestAgyRepairsItselfAfterWaiting(t *testing.T) {
	d := t.TempDir()
	bin := filepath.Join(d, "agy")
	writeScript(t, bin, `#!/bin/sh
echo "$2" >> "$(dirname "$0")/calls"
case "$2" in
  status) echo "Daemon status: not running" ;;
  start)  echo "starting" ;;
  stop)   echo "stopped" ;;
esac
`)
	s, _ := newTestSupervisor(t, &config.Config{AgyPath: bin})
	s.repairWait = 2 * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	done := make(chan struct{})
	go func() { s.runAgy(ctx, config.Instance{Name: "ag", Agent: config.AgentAgy}); close(done) }()
	deadline := time.Now().Add(25 * time.Second)
	for time.Now().Before(deadline) {
		b, _ := os.ReadFile(filepath.Join(d, "calls"))
		if strings.Contains(string(b), "stop") {
			cancel()
			<-done
			calls := strings.Fields(string(b))
			starts := 0
			for _, c := range calls {
				if c == "start" {
					starts++
				}
			}
			if starts < 2 {
				t.Fatalf("expected two starts before the repair, calls: %v", calls)
			}
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	cancel()
	<-done
	b, _ := os.ReadFile(filepath.Join(d, "calls"))
	t.Fatalf("agy was never repaired (stop + start); calls: %q", b)
}

// A claude host that never connects is restarted after the stuck limit.
func TestClaudeRestartedWhenNeverConnected(t *testing.T) {
	d := t.TempDir()
	bin := filepath.Join(d, "claude")
	writeScript(t, bin, `#!/bin/sh
echo run >> "$(dirname "$0")/runs"
echo "Connecting..."
exec sleep 60
`)
	s, _ := newTestSupervisor(t, &config.Config{ClaudePath: bin})
	s.stuckAfter = 2 * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	start := time.Now()
	fatal := s.claudeOnce(ctx, config.Instance{Name: "c", Agent: config.AgentClaude, Dir: d, Spawn: "same-dir"})
	if ctx.Err() != nil {
		t.Fatalf("claude was not restarted within %s", time.Since(start))
	}
	if fatal {
		t.Fatal("a stuck host is not something the user has to fix")
	}
	snap := s.store.Snapshot()
	if !strings.Contains(snap.Instances["c"].LastExit, "not connected") {
		t.Fatalf("last exit = %q", snap.Instances["c"].LastExit)
	}
}

// The user is told once per problem, and again only after it recovered.
func TestNeedsUserToldOnce(t *testing.T) {
	st := state.NewStore(t.TempDir())
	var mu sync.Mutex
	var got []string
	st.OnNeedsUser(func(name, hint string) { mu.Lock(); got = append(got, name+":"+hint); mu.Unlock() })
	set := func(status, hint string) {
		st.Update("a", func(in *state.Instance) { in.Status, in.Hint = status, hint })
	}
	set(state.Error, "sign in")
	set(state.Error, "sign in")
	set(state.Backoff, "sign in")
	set(state.Error, "sign in")
	set(state.Connected, "")
	set(state.Error, "sign in")
	set(state.Error, "") // no hint: not for the user
	mu.Lock()
	defer mu.Unlock()
	if len(got) != 2 {
		t.Fatalf("told %d times: %v", len(got), got)
	}
}

func TestSlept(t *testing.T) {
	base := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		gap  time.Duration
		want bool
	}{
		{time.Minute, false},
		{2 * time.Minute, false}, // a late tick, not a sleep
		{3*time.Minute + time.Second, true},
		{8 * time.Hour, true},
	}
	for _, c := range cases {
		if got := slept(base, base.Add(c.gap), time.Minute); got != c.want {
			t.Errorf("slept(gap %s) = %v, want %v", c.gap, got, c.want)
		}
	}
	// A short ticker (tests) still needs more than two minutes.
	if slept(base, base.Add(90*time.Second), 10*time.Second) {
		t.Error("90 s with a 10 s ticker counted as sleep")
	}
}
