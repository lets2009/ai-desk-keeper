package proc

import (
	"errors"
	"testing"
	"time"
)

func TestPoliteStopForcesAtOnceWhenAskFails(t *testing.T) {
	waitErr := make(chan error, 1)
	forced := false
	start := time.Now()
	politeStop(func() error { return errors.New("no console") },
		func() { forced = true; waitErr <- nil }, waitErr, time.Hour, time.Hour)
	if !forced {
		t.Fatal("not forced")
	}
	if d := time.Since(start); d > time.Second {
		t.Fatalf("waited %v before forcing", d)
	}
}

func TestPoliteStopNoForceWhenItExits(t *testing.T) {
	waitErr := make(chan error, 1)
	forced := false
	politeStop(func() error { waitErr <- nil; return nil },
		func() { forced = true }, waitErr, time.Hour, time.Hour)
	if forced {
		t.Fatal("forced although the process stopped")
	}
}

func TestPoliteStopForcesAfterGrace(t *testing.T) {
	waitErr := make(chan error, 1)
	forced := false
	start := time.Now()
	politeStop(func() error { return nil },
		func() { forced = true; waitErr <- nil }, waitErr, 50*time.Millisecond, time.Hour)
	if !forced || time.Since(start) < 50*time.Millisecond {
		t.Fatalf("forced=%v after %v", forced, time.Since(start))
	}
}
