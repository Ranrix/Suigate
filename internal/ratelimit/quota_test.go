package ratelimit

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

// fakeClock drives both the tracker's clock and miniredis's "current time"
// (miniredis uses it to interpret EXPIREAT absolute times).
type fakeClock struct {
	mu sync.Mutex
	t  time.Time
	mr *miniredis.Miniredis
}

func (c *fakeClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fakeClock) set(t time.Time) {
	c.mu.Lock()
	c.t = t
	c.mu.Unlock()
	c.mr.SetTime(t)
}

// today returns today's UTC midnight. Test times are derived from the real date rather than a
// hard-coded year, so expiry times are always in the future even if miniredis interprets
// EXPIREAT using the real clock.
func today() time.Time {
	n := time.Now().UTC()
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
}

func newTracker(t *testing.T, start time.Time, opts ...QuotaOption) (*RedisQuotaTracker, *miniredis.Miniredis, *fakeClock) {
	t.Helper()
	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = client.Close() })

	clk := &fakeClock{mr: mr}
	clk.set(start)
	all := append([]QuotaOption{WithQuotaClock(clk.now)}, opts...)
	return NewRedisQuotaTracker(client, all...), mr, clk
}

// Rejected requests must not increase the count.
func TestConsumeRejectsWithoutCounting(t *testing.T) {
	qt, _, _ := newTracker(t, today().Add(10*time.Hour))
	ctx := context.Background()

	allowed := 0
	for i := 0; i < 10; i++ {
		_, ok, err := qt.Consume(ctx, "tenant-a", 3)
		if err != nil {
			t.Fatalf("Consume failed: %v", err)
		}
		if ok {
			allowed++
		}
	}
	if allowed != 3 {
		t.Errorf("cap=3 should allow 3 requests, got %d", allowed)
	}
	if used, _ := qt.Usage(ctx, "tenant-a"); used != 3 {
		t.Errorf("rejected requests should not count toward usage, want 3, got %d", used)
	}
}

// Regression: with cap=1, A is allowed and B is rejected (incrementing on rejection would push the
// count to 2); after A fails and is refunded the count would still be 1, wrongly rejecting C even
// though the tenant's real usage is 0.
func TestRefundAfterRejectionFreesRealCapacity(t *testing.T) {
	qt, _, _ := newTracker(t, today().Add(10*time.Hour))
	ctx := context.Background()

	a, ok, err := qt.Consume(ctx, "t", 1)
	if err != nil || !ok {
		t.Fatalf("A should be allowed: ok=%v err=%v", ok, err)
	}
	if _, ok, _ := qt.Consume(ctx, "t", 1); ok {
		t.Fatal("B should be rejected because the quota is exhausted")
	}
	if _, err := qt.Refund(ctx, a); err != nil {
		t.Fatalf("refund failed: %v", err)
	}
	if _, ok, _ := qt.Consume(ctx, "t", 1); !ok {
		t.Error("after refunding A usage should return to 0, so C should be allowed")
	}
}

// Refunding a missing key must not create a new key (e.g. a -1 key that is then patched up).
func TestRefundOnMissingKeyCreatesNothing(t *testing.T) {
	qt, mr, clk := newTracker(t, today().Add(10*time.Hour))
	key := quotaKey("ghost", clk.now())

	left, err := qt.Refund(context.Background(), Reservation{Key: key})
	if err != nil || left != 0 {
		t.Fatalf("want (0, nil), got (%d, %v)", left, err)
	}
	if mr.Exists(key) {
		t.Error("refund should not create a key")
	}
}

func TestRefundNeverGoesNegative(t *testing.T) {
	qt, mr, _ := newTracker(t, today().Add(10*time.Hour))
	ctx := context.Background()

	res, _, _ := qt.Consume(ctx, "t", 5)
	for i := 0; i < 3; i++ { // more refunds than charges
		if _, err := qt.Refund(ctx, res); err != nil {
			t.Fatalf("refund failed: %v", err)
		}
	}
	if got, _ := mr.Get(res.Key); got != "0" {
		t.Errorf("count should be clamped at 0, got %q", got)
	}
}

func TestEmptyReservationRefundIsNoop(t *testing.T) {
	qt, _, _ := newTracker(t, today().Add(10*time.Hour))
	if left, err := qt.Refund(context.Background(), Reservation{}); err != nil || left != 0 {
		t.Errorf("empty Reservation should be a no-op, got (%d, %v)", left, err)
	}
}

// Reserved at 23:59:59 and refunded after failing at 00:00:01 the next day: the refund must go
// to yesterday's key, not create one on the new day's key.
func TestRefundTargetsReservationKeyAcrossMidnight(t *testing.T) {
	qt, mr, clk := newTracker(t, today().Add(23*time.Hour+59*time.Minute+59*time.Second))
	ctx := context.Background()

	res, ok, err := qt.Consume(ctx, "t", 10)
	if err != nil || !ok {
		t.Fatalf("Consume failed: ok=%v err=%v", ok, err)
	}

	clk.set(today().Add(24*time.Hour + time.Second)) // next day 00:00:01
	mr.FastForward(2 * time.Second)                  // miniredis TTLs don't advance on their own; advance manually

	left, err := qt.Refund(ctx, res)
	if err != nil || left != 0 {
		t.Fatalf("yesterday's key should still exist and be refunded to 0, got (%d, %v)", left, err)
	}
	if mr.Exists(quotaKey("t", clk.now())) {
		t.Error("refund should not leave anything on the new day's key")
	}
}

// dailyCap <= 0 semantics: unlimited, but still counted.
func TestZeroCapMeansUnlimitedButStillCounted(t *testing.T) {
	qt, _, _ := newTracker(t, today().Add(10*time.Hour))
	ctx := context.Background()

	for i := 0; i < 50; i++ {
		if _, ok, err := qt.Consume(ctx, "t", 0); err != nil || !ok {
			t.Fatalf("cap=0 should always allow, call %d: ok=%v err=%v", i+1, ok, err)
		}
	}
	if used, _ := qt.Usage(ctx, "t"); used != 50 {
		t.Errorf("unlimited usage should still be counted, want 50, got %d", used)
	}
}

// A missing expiry (e.g. a key without TTL left by a crash) is healed by the next Consume.
func TestMissingTTLIsHealedByNextConsume(t *testing.T) {
	qt, mr, _ := newTracker(t, today().Add(10*time.Hour))
	ctx := context.Background()

	res, _, _ := qt.Consume(ctx, "t", 10)
	if mr.TTL(res.Key) <= 0 {
		t.Fatal("key should have an expiry after the first Consume")
	}

	// Simulate a stale key without TTL. Don't use mr.SetTTL(key, 0): miniredis treats that as
	// "an entry with TTL 0" rather than "no TTL". mr.Set clears the expiry.
	if err := mr.Set(res.Key, "1"); err != nil {
		t.Fatalf("failed to create stale key: %v", err)
	}
	if mr.TTL(res.Key) != 0 {
		t.Fatal("precondition: key should have no TTL at this point")
	}
	if _, _, err := qt.Consume(ctx, "t", 10); err != nil {
		t.Fatalf("Consume failed: %v", err)
	}
	if ttl := mr.TTL(res.Key); ttl <= 0 || ttl > 25*time.Hour {
		t.Errorf("TTL should be restored to within about 1 day, got %v", ttl)
	}
}

// Never over-allocate under high concurrency: 200 concurrent requests compete for 50 units, exactly 50 succeed.
func TestConcurrentConsumeNeverExceedsCap(t *testing.T) {
	qt, _, _ := newTracker(t, today().Add(10*time.Hour))
	ctx := context.Background()

	const cap, workers = 50, 200
	var allowed atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, ok, err := qt.Consume(ctx, "t", cap)
			if err != nil {
				t.Errorf("Consume failed: %v", err)
				return
			}
			if ok {
				allowed.Add(1)
			}
		}()
	}
	wg.Wait()

	if got := allowed.Load(); got != cap {
		t.Errorf("should allow exactly %d, got %d", cap, got)
	}
	if used, _ := qt.Usage(ctx, "t"); used != cap {
		t.Errorf("usage should be exactly %d, got %d", cap, used)
	}
}

func TestDayBoundaryFollowsConfiguredLocation(t *testing.T) {
	cst := time.FixedZone("CST", 8*3600)
	base := today().Add(20 * time.Hour) // 20:00 UTC == 04:00 next day Beijing time

	utcTracker, _, _ := newTracker(t, base)
	cstTracker, _, _ := newTracker(t, base, WithQuotaLocation(cst))

	utcRes, _, _ := utcTracker.Consume(context.Background(), "t", 10)
	cstRes, _, _ := cstTracker.Consume(context.Background(), "t", 10)

	if want := "quota:t:" + base.UTC().Format("2006-01-02"); utcRes.Key != want {
		t.Errorf("date should default to UTC, want %s, got %s", want, utcRes.Key)
	}
	if want := "quota:t:" + base.In(cst).Format("2006-01-02"); cstRes.Key != want {
		t.Errorf("date should follow the configured time zone, want %s, got %s", want, cstRes.Key)
	}
	if utcRes.Key == cstRes.Key {
		t.Error("the two time zones should fall on different dates at this instant")
	}
}
