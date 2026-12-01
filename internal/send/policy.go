// Package send approves campaigns into message rows and delivers them with
// leased workers, a per-channel rate limit and a retry policy.
package send

import (
	"math"
	"time"
)

// RatePerChannel is the send cap in messages per second, per channel (the case's limit).
const RatePerChannel = 100

const (
	MaxAttempts  = 5  // 5xx / timeout / connection errors
	MaxThrottles = 20 // 429s are counted separately: throttling alone should not burn the error budget
	BackoffBase  = 500 * time.Millisecond
	BackoffCap   = 30 * time.Second
)

// Outcome of one provider call. Err is set for network errors and timeouts.
type Outcome struct {
	Status     int
	RetryAfter time.Duration
	ProviderID string
	Err        error
}

type Decision struct {
	Retry    bool
	Delay    time.Duration
	CountsAs string // "error" | "throttle"
}

// Decide is called after a failed call. attempt and throttles already include this failure.
func Decide(o Outcome, attempt, throttles int, rnd func() float64) Decision {
	switch {
	case o.Err == nil && o.Status == 429:
		d := o.RetryAfter
		if d <= 0 {
			d = time.Second
		}
		return Decision{Retry: throttles < MaxThrottles, Delay: d, CountsAs: "throttle"}
	case o.Err != nil || o.Status >= 500:
		return Decision{Retry: attempt < MaxAttempts, Delay: backoff(attempt, rnd), CountsAs: "error"}
	}
	return Decision{CountsAs: "error"} // other 4xx: the request itself is wrong; retrying won't help
}

// backoff is exponential with full jitter: uniform in [0, min(cap, base·2^(attempt-1))].
func backoff(attempt int, rnd func() float64) time.Duration {
	ceil := math.Min(float64(BackoffCap), float64(BackoffBase)*math.Pow(2, float64(attempt-1)))
	return time.Duration(rnd() * ceil)
}
