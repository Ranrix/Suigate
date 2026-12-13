package ratelimit

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func newLimiter(t *testing.T) (*RedisLimiter, *miniredis.Miniredis, *redis.Client) {
	t.Helper()
	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	return NewRedisLimiter(client), mr, client
}

func TestLimiterBurstThenReject(t *testing.T) {
	rl, _, _ := newLimiter(t)
	ctx := context.Background()

	want := []bool{true, true, false, false}
	for i, w := range want {
		got, err := rl.Allow(ctx, "t", 1, 2) // rps=1 burst=2
		if err != nil {
			t.Fatalf("call %d failed: %v", i+1, err)
		}
		if got != w {
			t.Errorf("call %d: want %v, got %v", i+1, w, got)
		}
	}
}

// Tokens refill based on Redis's clock: advancing Redis time by 2s should restore 2 tokens.
func TestLimiterRefillsUsingRedisClock(t *testing.T) {
	rl, mr, _ := newLimiter(t)
	ctx := context.Background()
	base := time.Now()
	mr.SetTime(base)

	for i := 0; i < 2; i++ {
		_, _ = rl.Allow(ctx, "t", 1, 2)
	}
	if ok, _ := rl.Allow(ctx, "t", 1, 2); ok {
		t.Fatal("bucket should be empty")
	}

	mr.SetTime(base.Add(2 * time.Second))
	for i := 0; i < 2; i++ {
		if ok, err := rl.Allow(ctx, "t", 1, 2); err != nil || !ok {
			t.Fatalf("2 tokens should be refilled after 2s, call %d: ok=%v err=%v", i+1, ok, err)
		}
	}
	if ok, _ := rl.Allow(ctx, "t", 1, 2); ok {
		t.Error("should reject again once refilled tokens are used up")
	}
}

func TestLimiterIsolatesTenants(t *testing.T) {
	rl, _, _ := newLimiter(t)
	ctx := context.Background()

	_, _ = rl.Allow(ctx, "a", 1, 1)
	if ok, _ := rl.Allow(ctx, "a", 1, 1); ok {
		t.Fatal("tenant a's bucket should be empty")
	}
	if ok, _ := rl.Allow(ctx, "b", 1, 1); !ok {
		t.Error("tenant b should not be affected by tenant a")
	}
}

// The TTL must cover 2x the time to refill an empty bucket, so low-rps tenants don't get a free full bucket from early key expiry.
func TestLimiterTTLCoversRefillTime(t *testing.T) {
	rl, mr, _ := newLimiter(t)
	ctx := context.Background()

	_, _ = rl.Allow(ctx, "slow", 0.001, 5) // full refill takes 5000s
	if ttl := mr.TTL("ratelimit:slow"); ttl < 5000*time.Second {
		t.Errorf("TTL should be at least the refill time, got %v", ttl)
	}
	_, _ = rl.Allow(ctx, "fast", 100, 10)
	if ttl := mr.TTL("ratelimit:fast"); ttl < 3600*time.Second {
		t.Errorf("TTL lower bound should be 3600s, got %v", ttl)
	}
}

func TestLimiterReturnsErrorWhenRedisIsDown(t *testing.T) {
	rl, mr, _ := newLimiter(t)
	mr.Close()

	ok, err := rl.Allow(context.Background(), "t", 1, 1)
	if err == nil {
		t.Fatal("should return an error when Redis is unavailable so the caller can choose a fallback policy")
	}
	if ok {
		t.Error("should not report allowed together with an error")
	}
}
