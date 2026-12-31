package ratelimit

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

var errRedisDown = errors.New("redis down")

type fakeLimiter struct {
	allow bool
	err   error
	calls int
}

func (f *fakeLimiter) Allow(ctx context.Context, tenantID string, rps float64, burst int) (bool, error) {
	f.calls++
	return f.allow, f.err
}

type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) add(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

func TestFallbackLimiterDelegatesWhenPrimaryHealthy(t *testing.T) {
	primary := &fakeLimiter{allow: false}
	notified := 0
	fl := NewFallbackLimiter(primary, 3, func(string, error) { notified++ })

	ok, err := fl.Allow(context.Background(), "t", 10, 10)
	if err != nil || ok {
		t.Errorf("when primary is healthy its decision (reject) should be used as-is, got ok=%v err=%v", ok, err)
	}
	if notified != 0 {
		t.Error("should not notify without a fallback")
	}
}

func TestFallbackLimiterBoundsTrafficWhenRedisDown(t *testing.T) {
	primary := &fakeLimiter{err: errRedisDown}
	var notifiedTenants []string
	fl := NewFallbackLimiter(primary, 2, func(tenant string, err error) {
		notifiedTenants = append(notifiedTenants, tenant)
		if !errors.Is(err, errRedisDown) {
			t.Errorf("notification should carry the original error, got %v", err)
		}
	})
	clk := &clock{t: time.Now()}
	fl.now = clk.now

	// rps=10 burst=4, 2 replicas -> local rate=5, capacity=2
	var got []bool
	for i := 0; i < 4; i++ {
		ok, err := fl.Allow(context.Background(), "t", 10, 4)
		if err != nil {
			t.Fatalf("should not return an error after falling back: %v", err)
		}
		got = append(got, ok)
	}
	if want := []bool{true, true, false, false}; !equalBools(got, want) {
		t.Errorf("after fallback traffic should be bounded by local capacity, want %v got %v", want, got)
	}
	if len(notifiedTenants) != 4 || notifiedTenants[0] != "t" {
		t.Errorf("every fallback should notify, got %v", notifiedTenants)
	}

	clk.add(400 * time.Millisecond) // 5/s * 0.4s = 2 tokens
	for i := 0; i < 2; i++ {
		if ok, _ := fl.Allow(context.Background(), "t", 10, 4); !ok {
			t.Errorf("tokens should be refilled after 400ms, call %d was rejected", i+1)
		}
	}
	if ok, _ := fl.Allow(context.Background(), "t", 10, 4); ok {
		t.Error("should reject again once refilled tokens are used up")
	}
}

func TestFallbackLimiterNeverFullyBlocksATenant(t *testing.T) {
	fl := NewFallbackLimiter(&fakeLimiter{err: errRedisDown}, 100, nil)
	// burst=2 with 100 replicas: scaled capacity is below 1, so it should be at least 1
	if ok, _ := fl.Allow(context.Background(), "t", 1, 2); !ok {
		t.Error("capacity is at least 1, so the first request should be allowed")
	}
}

func TestFallbackLimiterIsolatesTenants(t *testing.T) {
	fl := NewFallbackLimiter(&fakeLimiter{err: errRedisDown}, 1, nil)
	_, _ = fl.Allow(context.Background(), "a", 1, 1)
	if ok, _ := fl.Allow(context.Background(), "a", 1, 1); ok {
		t.Fatal("a's local bucket should be empty")
	}
	if ok, _ := fl.Allow(context.Background(), "b", 1, 1); !ok {
		t.Error("b should not be affected by a")
	}
}

func equalBools(a, b []bool) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------------------

type fakeQuotaBackend struct {
	err                       error
	consumeCalls, refundCalls int
	lastRefund                Reservation
}

func (f *fakeQuotaBackend) Consume(ctx context.Context, tenantID string, dailyCap int) (Reservation, bool, error) {
	f.consumeCalls++
	if f.err != nil {
		return Reservation{}, false, f.err
	}
	return Reservation{Key: "quota:" + tenantID + ":primary", Used: 1}, true, nil
}

func (f *fakeQuotaBackend) Refund(ctx context.Context, res Reservation) (int64, error) {
	f.refundCalls++
	f.lastRefund = res
	return 0, nil
}

func newFallbackQuota(primary QuotaBackend, replicas int, clk *clock, notify FallbackNotify) *FallbackQuota {
	return NewFallbackQuota(primary, replicas, notify, WithFallbackClock(clk.now))
}

func TestFallbackQuotaDelegatesWhenPrimaryHealthy(t *testing.T) {
	primary := &fakeQuotaBackend{}
	fq := newFallbackQuota(primary, 2, &clock{t: time.Now()}, nil)

	res, ok, err := fq.Consume(context.Background(), "t", 10)
	if err != nil || !ok || res.Key != "quota:t:primary" {
		t.Errorf("should use the primary's result, got res=%+v ok=%v err=%v", res, ok, err)
	}
	if _, err := fq.Refund(context.Background(), res); err != nil || primary.refundCalls != 1 {
		t.Errorf("primary reservations should be refunded to primary, refundCalls=%d err=%v", primary.refundCalls, err)
	}
}

func TestFallbackQuotaCapsPerReplicaWhenRedisDown(t *testing.T) {
	primary := &fakeQuotaBackend{err: errRedisDown}
	notified := 0
	fq := newFallbackQuota(primary, 2, &clock{t: time.Now()}, func(string, error) { notified++ })

	// dailyCap=10, 2 replicas -> local cap 5
	allowed := 0
	var last Reservation
	for i := 0; i < 8; i++ {
		res, ok, err := fq.Consume(context.Background(), "t", 10)
		if err != nil {
			t.Fatalf("should not return an error after falling back: %v", err)
		}
		if ok {
			allowed++
			last = res
		}
	}
	if allowed != 5 {
		t.Errorf("local cap should be ceil(10/2)=5, allowed %d", allowed)
	}
	if notified != 8 {
		t.Errorf("every fallback should notify, got %d", notified)
	}

	// A local reservation is refunded locally, freeing one slot, and must not touch primary
	if _, err := fq.Refund(context.Background(), last); err != nil {
		t.Fatal(err)
	}
	if primary.refundCalls != 0 {
		t.Error("local reservations must never be refunded to Redis")
	}
	if _, ok, _ := fq.Consume(context.Background(), "t", 10); !ok {
		t.Error("a slot should be freed after the refund")
	}
}

func TestFallbackQuotaZeroCapIsUnlimited(t *testing.T) {
	fq := newFallbackQuota(&fakeQuotaBackend{err: errRedisDown}, 3, &clock{t: time.Now()}, nil)
	for i := 0; i < 100; i++ {
		if _, ok, _ := fq.Consume(context.Background(), "t", 0); !ok {
			t.Fatalf("dailyCap=0 means unlimited, call %d was rejected", i+1)
		}
	}
}

func TestFallbackQuotaLocalLedgerResetsAtMidnight(t *testing.T) {
	n := time.Now().UTC()
	clk := &clock{t: time.Date(n.Year(), n.Month(), n.Day(), 23, 0, 0, 0, time.UTC)}
	fq := newFallbackQuota(&fakeQuotaBackend{err: errRedisDown}, 1, clk, nil)

	if _, ok, _ := fq.Consume(context.Background(), "t", 1); !ok {
		t.Fatal("first request should be allowed")
	}
	if _, ok, _ := fq.Consume(context.Background(), "t", 1); ok {
		t.Fatal("second request on the same day should be rejected")
	}
	clk.add(2 * time.Hour) // cross midnight
	res, ok, _ := fq.Consume(context.Background(), "t", 1)
	if !ok {
		t.Error("counting should restart the next day")
	}
	if res.ResetAt.IsZero() || !res.ResetAt.After(clk.now()) {
		t.Errorf("ResetAt should be in the future, got %v", res.ResetAt)
	}
}

func TestFallbackQuotaRefundOfUnknownLocalKeyIsNoop(t *testing.T) {
	fq := newFallbackQuota(&fakeQuotaBackend{}, 1, &clock{t: time.Now()}, nil)
	if left, err := fq.Refund(context.Background(), Reservation{Key: "local:quota:gone:2000-01-01"}); err != nil || left != 0 {
		t.Errorf("want (0, nil), got (%d, %v)", left, err)
	}
}

var (
	_ Limiter      = (*RedisLimiter)(nil)
	_ QuotaBackend = (*RedisQuotaTracker)(nil)
	_ Limiter      = (*FallbackLimiter)(nil)
	_ QuotaBackend = (*FallbackQuota)(nil)
)
