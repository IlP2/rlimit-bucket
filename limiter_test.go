package main

import (
	"testing"
	"time"
)

func TestLimiterBurstAndRefill(t *testing.T) {
	l, err := NewLimiter(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(0, 0)
	l.now = func() time.Time { return now }
	if !l.Allow("stripe") {
		t.Fatal("first event should pass")
	}
	if !l.Allow("stripe") {
		t.Fatal("second event should pass")
	}
	if l.Allow("stripe") {
		t.Fatal("third event should be rejected")
	}
	now = now.Add(500 * time.Millisecond)
	if !l.Allow("stripe") {
		t.Fatal("refill should allow one event")
	}
}

func TestLimiterKeepsKeysSeparate(t *testing.T) {
	l, err := NewLimiter(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !l.Allow("stripe") {
		t.Fatal("first stripe event should pass")
	}
	if l.Allow("stripe") {
		t.Fatal("second stripe event should be rejected")
	}
	if !l.Allow("github") {
		t.Fatal("github should have its own bucket")
	}
}
