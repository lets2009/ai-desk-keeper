//go:build !windows

package proc

import (
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The test binary plays a host (PROC_TEST_ROLE=host) that starts one
// session (PROC_TEST_ROLE=session) in its own process group, as Claude does.
func TestMain(m *testing.M) {
	switch os.Getenv("PROC_TEST_ROLE") {
	case "host":
		runHost()
	case "session":
		runSession()
	}
	os.Exit(m.Run())
}

func note(s string) {
	f, _ := os.OpenFile(os.Getenv("PROC_TEST_FILE"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	f.WriteString(s + "\n")
	f.Close()
}

func runHost() {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	child := exec.Command(os.Args[0])
	child.Env = append(os.Environ(), "PROC_TEST_ROLE=session")
	_ = child.Start()
	note("host ready")
	s := <-sig
	note("host " + s.String())
	_ = child.Process.Signal(syscall.SIGTERM) // the host stops its session itself
	_ = child.Wait()
	os.Exit(0)
}

func runSession() {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	note("session ready")
	note("session " + (<-sig).String())
	os.Exit(0)
}

func TestStopAsksOnlyTheHost(t *testing.T) {
	file := filepath.Join(t.TempDir(), "notes")
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "PROC_TEST_ROLE=host", "PROC_TEST_FILE="+file)
	Setup(cmd)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	waitErr := make(chan error, 1)
	go func() { waitErr <- cmd.Wait() }()
	for i := 0; i < 100; i++ {
		b, _ := os.ReadFile(file)
		if strings.Contains(string(b), "host ready") && strings.Contains(string(b), "session ready") {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	stopSteps(cmd.Process.Pid, waitErr, 10*time.Second, time.Second)
	b, _ := os.ReadFile(file)
	got := string(b)
	if !strings.Contains(got, "host interrupt") {
		t.Fatalf("host was not asked to stop:\n%s", got)
	}
	if strings.Contains(got, "session interrupt") {
		t.Fatalf("the session got the Ctrl-C itself (it would count as finished):\n%s", got)
	}
	if !strings.Contains(got, "session terminated") {
		t.Fatalf("the host did not stop its session:\n%s", got)
	}
}
