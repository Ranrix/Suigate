package middleware

import (
	"testing"
	"time"
)

func TestRetryAfterForRate(t *testing.T) {
	cases := []struct {
		rps  float64
		want int
	}{
		{10, 1}, {2, 1}, {1, 1}, {3, 1},
		{0.5, 2}, {0.1, 10}, {0.3, 4},
		{0, 1}, {-5, 1},
	}
	for _, tc := range cases {
		if got := retryAfterForRate(tc.rps); got != tc.want {
			t.Errorf("rps=%v: want %d, got %d", tc.rps, tc.want, got)
		}
	}
}

func TestSecondsUntil(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name  string
		reset time.Time
		want  int
	}{
		{"unknown", time.Time{}, 0},
		{"1.2s rounds up", now.Add(1200 * time.Millisecond), 2},
		{"exactly 90s", now.Add(90 * time.Second), 90},
		{"one hour", now.Add(time.Hour), 3600},
		{"expired returns at least 1", now.Add(-time.Minute), 1},
		{"under 1s returns at least 1", now.Add(10 * time.Millisecond), 1},
	}
	for _, tc := range cases {
		if got := secondsUntil(tc.reset, now); got != tc.want {
			t.Errorf("%s: want %d, got %d", tc.name, tc.want, got)
		}
	}
}
