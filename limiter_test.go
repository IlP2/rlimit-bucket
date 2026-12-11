package main

import (
	"bytes"
	"strings"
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
	snap := l.Snapshot()
	if snap.Allowed != 3 || snap.Rejected != 1 {
		t.Fatalf("unexpected totals: %+v", snap)
	}
	if snap.RejectedByKey["stripe"] != 1 {
		t.Fatalf("unexpected per-key rejections: %+v", snap.RejectedByKey)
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
	snap := l.Snapshot()
	if snap.RejectedByKey["stripe"] != 1 {
		t.Fatalf("unexpected per-key rejections: %+v", snap.RejectedByKey)
	}
}

func TestRunReportsRejectedByKey(t *testing.T) {
	input := strings.Join([]string{
		`{"id":"evt_1","source":"stripe"}`,
		`{"id":"evt_2","source":"stripe"}`,
		`{"id":"evt_3","source":"github"}`,
	}, "\n")
	var out, errOut bytes.Buffer
	code := run([]string{"--rate", "1", "--burst", "1"}, strings.NewReader(input), &out, &errOut)
	if code != 0 {
		t.Fatalf("run exit=%d stderr=%s", code, errOut.String())
	}
	text := out.String()
	if !strings.Contains(text, `"rejected": 1`) {
		t.Fatalf("missing rejected count: %s", text)
	}
	if !strings.Contains(text, `"stripe": 1`) {
		t.Fatalf("missing per-key count: %s", text)
	}
}

func TestRunRejectsBadFlags(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"--rate", "0"}, strings.NewReader(""), &out, &errOut)
	if code != 2 {
		t.Fatalf("run exit=%d, want 2", code)
	}
}
