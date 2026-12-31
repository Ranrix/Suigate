package middleware

import (
	"math"
	"time"
)

// retryAfterForRate returns the whole number of seconds needed for the token
// bucket to refill one token (rounded up, at least 1). The limiter only answers
// allow/deny and does not report the exact wait time, so this estimates 1/rps,
// which is a conservative and sufficient minimum wait for clients.
func retryAfterForRate(rps float64) int {
	if rps <= 0 {
		return 1
	}
	s := int(math.Ceil(1 / rps))
	if s < 1 {
		return 1
	}
	return s
}

// secondsUntil returns the whole number of seconds until reset (rounded up, at
// least 1). A zero reset means unknown and returns 0, in which case the caller
// omits Retry-After.
func secondsUntil(reset, now time.Time) int {
	if reset.IsZero() {
		return 0
	}
	s := int(math.Ceil(reset.Sub(now).Seconds()))
	if s < 1 {
		return 1
	}
	return s
}
