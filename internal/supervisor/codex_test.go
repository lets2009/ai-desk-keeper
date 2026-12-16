package supervisor

import "testing"

func TestParseCodexResult(t *testing.T) {
	out := "note: update available\n{\"mode\":\"daemon\",\"status\":\"connected\",\"daemon\":{\"status\":\"alreadyRunning\"}}"
	r, ok := ParseCodexResult(out)
	if !ok || r.Status != "connected" || r.Daemon.Status != "alreadyRunning" {
		t.Fatalf("got %+v %v", r, ok)
	}
	if _, ok := ParseCodexResult("Error: not signed in"); ok {
		t.Fatal("should not parse")
	}
}
