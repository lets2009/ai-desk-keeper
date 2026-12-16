//go:build !windows

package supervisor

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lets2009/ai-remote-keeper/internal/config"
	"github.com/lets2009/ai-remote-keeper/internal/state"
)

// A stand-in for agy on Windows: start says the daemon started, but status
// keeps saying "not registered".
const fakeAgy = `#!/bin/sh
case "$2" in
  status) echo "Daemon status: not registered"; echo "Instance name: ag" ;;
  start)  echo "Instance name set to \"ag\"."; echo "Remote-control daemon started." ; echo started >> "$(dirname "$0")/starts" ;;
esac
`

func TestAgyTrustsStartedWhenStatusIsUnreliable(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "agy")
	if err := os.WriteFile(bin, []byte(fakeAgy), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "logs"), 0o700); err != nil {
		t.Fatal(err)
	}
	s := &Supervisor{stateDir: dir, store: state.NewStore(dir), agyPath: bin}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	done := make(chan struct{})
	go func() { s.runAgy(ctx, config.Instance{Name: "ag", Agent: config.AgentAgy}); close(done) }()
	deadline := time.Now().Add(5 * time.Second)
	var got string
	for time.Now().Before(deadline) {
		if in := s.store.Snapshot().Instances["ag"]; in != nil {
			got = in.Status
		}
		if got == state.Running {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if got != state.Running {
		t.Fatalf("status %q, want running", got)
	}
	cancel()
	<-done
	b, _ := os.ReadFile(filepath.Join(dir, "starts"))
	if n := len(b) / len("started\n"); n != 1 {
		t.Fatalf("agy start ran %d times, want 1", n)
	}
}

func TestAgyStatusFormats(t *testing.T) {
	for out, want := range map[string]string{
		"Daemon status: running\nInstance name: a":                                 "running",
		"Daemon state = running\nDaemon pid = 785\nDaemon state = active\nLogs: x": "running",
		"Daemon state = not running":                                               "not running",
	} {
		m := agyStatusRe.FindStringSubmatch(out)
		if m == nil || strings.ToLower(strings.TrimSpace(m[1])) != want {
			t.Errorf("%q -> %v, want %q", out, m, want)
		}
	}
}
