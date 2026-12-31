package ratelimit

import (
	"context"
	"testing"
	"time"
)

func TestLocalLimiterFixedWindow(t *testing.T) {
	now := time.Unix(1000, 0)
	limiter := New(nil)
	limiter.now = func() time.Time { return now }

	for i := 0; i < 2; i++ {
		if allowed, _ := limiter.Allow(context.Background(), "login:ip", 2, time.Minute); !allowed {
			t.Fatalf("attempt %d should be allowed", i+1)
		}
	}
	if allowed, retry := limiter.Allow(context.Background(), "login:ip", 2, time.Minute); allowed || retry <= 0 {
		t.Fatalf("third attempt should be blocked with retry, got allowed=%v retry=%v", allowed, retry)
	}
	now = now.Add(time.Minute)
	if allowed, _ := limiter.Allow(context.Background(), "login:ip", 2, time.Minute); !allowed {
		t.Fatal("attempt after window expiry should be allowed")
	}
}
