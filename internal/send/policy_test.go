package send

import (
	"errors"
	"testing"
	"time"
)

func TestDecide(t *testing.T) {
	one := func() float64 { return 0.999999 } // worst-case jitter: delay ≈ cap
	cases := []struct {
		name      string
		o         Outcome
		attempt   int // error attempts so far, including this one
		throttles int // 429s so far, including this one
		retry     bool
		maxDelay  time.Duration
		countsAs  string
	}{
		{"429 honors Retry-After", Outcome{Status: 429, RetryAfter: 2 * time.Second}, 0, 1, true, 2 * time.Second, "throttle"},
		{"429 without header waits 1s", Outcome{Status: 429}, 0, 1, true, time.Second, "throttle"},
		{"20th 429 gives up", Outcome{Status: 429}, 0, 20, false, 0, "throttle"},
		{"503 attempt 1", Outcome{Status: 503}, 1, 0, true, 500 * time.Millisecond, "error"},
		{"500 attempt 4", Outcome{Status: 500}, 4, 0, true, 4 * time.Second, "error"},
		{"5th error gives up", Outcome{Status: 503}, 5, 0, false, 0, "error"},
		{"timeout retries", Outcome{Err: errors.New("timeout")}, 1, 0, true, 500 * time.Millisecond, "error"},
		{"400 gives up at once", Outcome{Status: 400}, 1, 0, false, 0, "error"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := Decide(c.o, c.attempt, c.throttles, one)
			if d.Retry != c.retry || d.CountsAs != c.countsAs {
				t.Fatalf("Decide = %+v", d)
			}
			if c.retry && (d.Delay > c.maxDelay || d.Delay < c.maxDelay*9/10) {
				t.Fatalf("delay = %v, want ≈ %v", d.Delay, c.maxDelay)
			}
		})
	}
}

func TestDecideDelayCappedAt30s(t *testing.T) {
	// The cap is reachable only if MaxAttempts grows; check the formula directly.
	if d := backoff(12, func() float64 { return 0.999999 }); d > 30*time.Second {
		t.Fatalf("backoff = %v, want ≤ 30s", d)
	}
	if d := backoff(1, func() float64 { return 0 }); d != 0 {
		t.Fatalf("full jitter lower bound = %v, want 0", d)
	}
}
