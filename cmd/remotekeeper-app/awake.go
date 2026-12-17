package main

import "sync"

// awake keeps the computer from sleeping while hosts stand by. Set is
// cheap to call again and again: it only acts when the wish changes.
type awake struct {
	mu sync.Mutex
	on bool
	sys
}

func (a *awake) Set(on bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if on == a.on {
		return
	}
	if err := a.sys.set(on); err != nil {
		return
	}
	a.on = on
}
