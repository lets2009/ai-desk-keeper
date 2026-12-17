package supervisor

import (
	"bytes"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/lets2009/ai-remote-keeper/internal/config"
	"github.com/lets2009/ai-remote-keeper/internal/state"
)

func TestClaudeArgs(t *testing.T) {
	got := strings.Join(ClaudeArgs(config.Instance{Name: "m", Spawn: "worktree", Capacity: 8, PermissionMode: "auto", ExtraArgs: []string{"--no-chrome"}}), " ")
	want := "remote-control --name m --spawn=worktree --capacity=8 --permission-mode auto --no-chrome"
	if got != want {
		t.Fatalf("got %q", got)
	}
}

func TestScanClaude(t *testing.T) {
	s := &Supervisor{store: state.NewStore(t.TempDir())}
	out := "\x1b[1A\x1b[J·✔︎· Connected · dir\n    Capacity: 2/8 · New sessions\nContinue coding in the Claude mobile app or https://claude.ai/code/session_ABC123\n"
	var log bytes.Buffer
	if fatal := s.scanClaude(strings.NewReader(out), &log, config.Instance{Name: "m", Dir: "/d"}, new(atomic.Int64), nil); fatal {
		t.Fatal("not fatal")
	}
	st := s.store
	st.Update("m", func(in *state.Instance) {
		if in.Status != state.Connected || in.Capacity != "2/8" || in.SessionURL != "https://claude.ai/code/session_ABC123" {
			t.Fatalf("state %+v", in)
		}
	})
	if strings.Contains(log.String(), "\x1b") {
		t.Fatal("ANSI escapes left in log")
	}
}

func TestScanClaudeUntrusted(t *testing.T) {
	s := &Supervisor{store: state.NewStore(t.TempDir())}
	var log bytes.Buffer
	fatal := s.scanClaude(strings.NewReader("Error: Workspace not trusted. Please run `claude` in /d first\n"), &log, config.Instance{Name: "m", Dir: "/d"}, new(atomic.Int64), nil)
	if !fatal {
		t.Fatal("expected fatal")
	}
}

func TestScanClaudeNotLoggedIn(t *testing.T) {
	s := &Supervisor{store: state.NewStore(t.TempDir())}
	var log bytes.Buffer
	if !s.scanClaude(strings.NewReader("Error: You must be logged in to use Remote Control.\n"), &log, config.Instance{Name: "m", Dir: "/d"}, new(atomic.Int64), nil) {
		t.Fatal("expected fatal")
	}
	s.store.Update("m", func(in *state.Instance) {
		if !strings.Contains(in.Hint, "sign in to Claude Code") {
			t.Fatalf("hint %q", in.Hint)
		}
	})
}
