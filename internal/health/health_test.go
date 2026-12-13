package health

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestRunReportsEveryCheck(t *testing.T) {
	p := NewProber(time.Second, 0,
		Check{Name: "redis", Fn: func(context.Context) error { return nil }},
		Check{Name: "postgres", Fn: func(context.Context) error { return errors.New("connection refused") }},
	)

	results, healthy := p.Run(context.Background())

	if healthy {
		t.Error("overall status should be unhealthy when a check fails")
	}
	if len(results) != 2 {
		t.Fatalf("both checks should be reported (no short-circuit on failure), got %d", len(results))
	}
	if !results[0].OK || results[0].Name != "redis" {
		t.Errorf("unexpected redis check result: %+v", results[0])
	}
	if results[1].OK || results[1].Error == "" {
		t.Errorf("postgres should fail with a reason: %+v", results[1])
	}
}

func TestRunTimesOutSlowCheck(t *testing.T) {
	blocked := make(chan struct{})
	defer close(blocked)

	p := NewProber(20*time.Millisecond, 0, Check{
		Name: "redis",
		Fn: func(ctx context.Context) error {
			select {
			case <-blocked:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		},
	})

	start := time.Now()
	_, healthy := p.Run(context.Background())

	if healthy {
		t.Error("a timed-out check should be reported as failed")
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("probe should return within the timeout, took %s", elapsed)
	}
}

func TestCacheAvoidsRepeatedProbing(t *testing.T) {
	calls := 0
	p := NewProber(time.Second, 500*time.Millisecond, Check{
		Name: "redis",
		Fn:   func(context.Context) error { calls++; return nil },
	})

	now := time.Now()
	p.now = func() time.Time { return now }

	p.Run(context.Background())
	p.Run(context.Background())
	if calls != 1 {
		t.Errorf("should not re-probe within the cache TTL, ran %d times", calls)
	}

	// After advancing past cache expiry, it should probe again
	now = now.Add(time.Second)
	p.Run(context.Background())
	if calls != 2 {
		t.Errorf("should re-probe after cache expiry, ran %d times", calls)
	}
}

func TestCachedSliceIsCopied(t *testing.T) {
	p := NewProber(time.Second, time.Minute, Check{
		Name: "redis", Fn: func(context.Context) error { return nil },
	})

	results, _ := p.Run(context.Background())
	results[0].OK = false // mutate the caller's copy

	again, healthy := p.Run(context.Background())
	if !again[0].OK || !healthy {
		t.Error("mutating the returned slice should not affect the cache")
	}
}

func TestStringSummarisesFailure(t *testing.T) {
	p := NewProber(time.Second, 0)
	summary := p.String([]Result{{Name: "redis", OK: false}, {Name: "postgres", OK: true}}, false)
	if !strings.Contains(summary, "redis") {
		t.Errorf("summary should list failed check names, got: %s", summary)
	}
}
