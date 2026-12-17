package supervisor

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lets2009/ai-remote-keeper/internal/config"
	"github.com/lets2009/ai-remote-keeper/internal/state"
)

// frame is one redraw of the Claude host's status screen.
const frame = "\x1b[1A\x1b[J·✔︎· Connected · ai-syain · main\n" +
	"Capacity: 3/16 · New sessions will be created in the current directory\n" +
	"\x1b]8;;https://claude.ai/code/session_ABC?from=cli\x07run /login fix\x1b]8;;\x07\n" +
	"space to show QR code · w to toggle spawn mode\n"

func TestScanClaudeRedrawsAreWrittenOnce(t *testing.T) {
	s := &Supervisor{store: state.NewStore(t.TempDir())}
	var log bytes.Buffer
	lost := false
	fatal := s.scanClaude(strings.NewReader(strings.Repeat(frame, 500)), &log,
		config.Instance{Name: "m", Dir: "/d"}, new(atomic.Int64), func() { lost = true })
	if fatal || lost {
		t.Fatalf("a session titled \"run /login fix\" was read as a sign-in problem (fatal=%v lost=%v)", fatal, lost)
	}
	if n := strings.Count(log.String(), "\n"); n != 4 {
		t.Fatalf("500 redraws wrote %d lines, want 4:\n%s", n, log.String())
	}
	if strings.ContainsAny(log.String(), "\x1b\x07") {
		t.Fatalf("escape codes left in the log: %q", log.String())
	}
	s.store.Update("m", func(in *state.Instance) {
		if in.SessionURL != "https://claude.ai/code/session_ABC" || in.Status != state.Connected {
			t.Fatalf("state %+v", in)
		}
	})
}

func TestScanClaudeSignInExpired(t *testing.T) {
	for _, msg := range []string{
		"Claude.ai login expired — run /login to restore Remote Control",
		"Failed to authenticate: OAuth token revoked. Please log in again or contact your administrator.",
		"API Error: 401 Invalid API key · Please run /login",
		"OAuth token has expired",
		"Authentication timed out. Run claude and sign in again.",
	} {
		s := &Supervisor{store: state.NewStore(t.TempDir())}
		var log bytes.Buffer
		lost := false
		fatal := s.scanClaude(strings.NewReader("·✔︎· Connected · d\n"+msg+"\n"), &log,
			config.Instance{Name: "m", Dir: "/d"}, new(atomic.Int64), func() { lost = true })
		if !fatal || !lost {
			t.Errorf("%q: fatal=%v lost=%v", msg, fatal, lost)
		}
		s.store.Update("m", func(in *state.Instance) {
			if in.Hint != signInHint || in.LastError != msg {
				t.Errorf("%q: state %+v", msg, in)
			}
		})
	}
}

func TestScanClaudeSessionFailure401IsNotSignIn(t *testing.T) {
	s := &Supervisor{store: state.NewStore(t.TempDir())}
	var log bytes.Buffer
	lost := false
	s.scanClaude(strings.NewReader("[19:00:27] Session failed: RemoteIO: transport closed permanently (code 401) cse_01\n"), &log,
		config.Instance{Name: "m", Dir: "/d"}, new(atomic.Int64), func() { lost = true })
	if lost {
		t.Fatal("one session's 401 stopped the whole host")
	}
}

func TestLineFilter(t *testing.T) {
	now := time.Unix(0, 0)
	f := newLineFilter(time.Minute)
	f.now = func() time.Time { return now }
	if !f.fresh("a") || f.fresh("a") || !f.fresh("b") {
		t.Fatal("first sight should be fresh, a repeat should not")
	}
	now = now.Add(2 * time.Minute)
	if !f.fresh("a") {
		t.Fatal("after the quiet time a line is written again")
	}
}

func TestRotLogRotatesWhileOpen(t *testing.T) {
	p := filepath.Join(t.TempDir(), "h.log")
	l := &rotLog{path: p, max: 100}
	if err := l.open(); err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	line := []byte(strings.Repeat("x", 40) + "\n")
	for i := 0; i < 10; i++ {
		if _, err := l.Write(line); err != nil {
			t.Fatal(err)
		}
	}
	cur, _ := os.Stat(p)
	old, err := os.Stat(p + ".1")
	if err != nil || cur.Size() > 200 || old.Size() > 200 {
		t.Fatalf("not rotated: cur=%v old=%v err=%v", cur.Size(), old, err)
	}
}
