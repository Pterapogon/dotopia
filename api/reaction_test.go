package main

import (
	"testing"
	"time"
)

func TestReactions(t *testing.T) {
	o := newOffice(testPlan())
	a := o.join()
	o.join()
	now := time.Now()
	o.mu.Lock()
	o.react(a, "unknown", now)
	o.react(a, "wave", now)
	o.react(a, "like", now.Add(time.Millisecond))
	o.mu.Unlock()
	if playerFor(t, o, 2, 1).Reaction != "wave" || playerFor(t, o, 1, 2).Reaction != "" {
		t.Fatal("recipient or rate limit")
	}
	o.mu.Lock()
	o.react(a, "clap", now.Add(time.Second))
	o.mu.Unlock()
	o.clearReaction(1, now)
	if playerFor(t, o, 2, 1).Reaction != "clap" {
		t.Fatal("stale timer")
	}
	o.clearReaction(1, now.Add(time.Second))
	if playerFor(t, o, 2, 1).Reaction != "" {
		t.Fatal("expiry")
	}
}
