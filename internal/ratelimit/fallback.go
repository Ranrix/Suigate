package ratelimit

import (
	"context"
	"math"
	"strings"
	"sync"
	"time"
)

// Problem addressed here: when Redis fails, both rate limiting and quotas fail open (allow).
// That preserves availability, but means tenants can make unlimited calls during the outage
// and saturate the GPUs.
//
// Compromise: when Redis is unavailable, instead of allowing unconditionally, degrade to
// per-replica in-memory limiting. Each replica gets 1/N of the total allowance (N = expected
// replica count), so N replicas together roughly equal the total. It is imprecise (replica
// count changes and uneven load introduce error), but it turns "unbounded" into "bounded".
//
// Known limitations (accepted by design):
//   - local counters are lost on process restart;
//   - local usage during degradation is not written back to Redis, so tenants get a full
//     allowance again after recovery.
// Exact accounting would require a persistent WAL or backfill mechanism, which belongs to the billing system.

// Limiter is the rate limiter interface wrapped by FallbackLimiter (*RedisLimiter satisfies it).
type Limiter interface {
	Allow(ctx context.Context, tenantID string, rps float64, burst int) (bool, error)
}

// FallbackNotify is called on every fallback, for recording metrics and (sampled) logs.
type FallbackNotify func(tenantID string, err error)

// FallbackLimiter prefers the primary (Redis) and falls back to a local token bucket when the primary errors.
// It never propagates the primary's error: the decision comes either from the primary or from the local bucket.
type FallbackLimiter struct {
	primary Limiter
	share   float64
	notify  FallbackNotify
	now     func() time.Time

	mu      sync.Mutex
	buckets map[string]*localBucket
}

type localBucket struct {
	tokens float64
	last   time.Time
}

// NewFallbackLimiter creates a limiter with a local fallback. expectedReplicas is the gateway replica
// count (< 1 is treated as 1). The local bucket's rate and capacity are scaled by 1/expectedReplicas
// (capacity is at least 1, so a tenant is never fully blocked).
func NewFallbackLimiter(primary Limiter, expectedReplicas int, notify FallbackNotify) *FallbackLimiter {
	if expectedReplicas < 1 {
		expectedReplicas = 1
	}
	return &FallbackLimiter{
		primary: primary,
		share:   1 / float64(expectedReplicas),
		notify:  notify,
		now:     time.Now,
		buckets: make(map[string]*localBucket),
	}
}

func (f *FallbackLimiter) Allow(ctx context.Context, tenantID string, rps float64, burst int) (bool, error) {
	ok, err := f.primary.Allow(ctx, tenantID, rps, burst)
	if err == nil {
		return ok, nil
	}
	if f.notify != nil {
		f.notify(tenantID, err)
	}
	return f.allowLocal(tenantID, rps, burst), nil
}

func (f *FallbackLimiter) allowLocal(tenantID string, rps float64, burst int) bool {
	rate := rps * f.share
	capacity := math.Max(1, math.Ceil(float64(burst)*f.share))
	now := f.now()

	f.mu.Lock()
	defer f.mu.Unlock()

	b, ok := f.buckets[tenantID]
	if !ok {
		b = &localBucket{tokens: capacity, last: now}
		f.buckets[tenantID] = b
	}
	elapsed := now.Sub(b.last).Seconds()
	if elapsed < 0 {
		elapsed = 0
	}
	b.tokens = math.Min(capacity, b.tokens+elapsed*rate)
	b.last = now

	if b.tokens >= 1 {
		b.tokens--
		return true
	}
	return false
}

// ---------------------------------------------------------------------------

// QuotaBackend is the quota interface wrapped by FallbackQuota (*RedisQuotaTracker satisfies it).
type QuotaBackend interface {
	Consume(ctx context.Context, tenantID string, dailyCap int) (Reservation, bool, error)
	Refund(ctx context.Context, res Reservation) (int64, error)
}

// FallbackQuota prefers the primary (Redis) and falls back to local daily counters when the primary errors.
// Local reservation keys carry a "local:" prefix, which Refund uses to decide whether to refund locally
// or to Redis. Even if Redis recovers while a request is in flight, a local reservation is never
// mistakenly refunded to Redis.
type FallbackQuota struct {
	primary  QuotaBackend
	replicas int
	notify   FallbackNotify
	now      func() time.Time
	loc      *time.Location

	mu     sync.Mutex
	day    string
	counts map[string]int64
}

const localKeyPrefix = "local:"

// FallbackQuotaOption customizes FallbackQuota behavior.
type FallbackQuotaOption func(*FallbackQuota)

// WithFallbackClock injects a clock (for tests).
func WithFallbackClock(now func() time.Time) FallbackQuotaOption {
	return func(f *FallbackQuota) { f.now = now }
}

// WithFallbackLocation sets the time zone for day boundaries; it must match the RedisQuotaTracker's.
func WithFallbackLocation(loc *time.Location) FallbackQuotaOption {
	return func(f *FallbackQuota) {
		if loc != nil {
			f.loc = loc
		}
	}
}

func NewFallbackQuota(primary QuotaBackend, expectedReplicas int, notify FallbackNotify, opts ...FallbackQuotaOption) *FallbackQuota {
	if expectedReplicas < 1 {
		expectedReplicas = 1
	}
	f := &FallbackQuota{
		primary:  primary,
		replicas: expectedReplicas,
		notify:   notify,
		now:      time.Now,
		loc:      time.UTC,
		counts:   make(map[string]int64),
	}
	for _, opt := range opts {
		opt(f)
	}
	return f
}

func (f *FallbackQuota) Consume(ctx context.Context, tenantID string, dailyCap int) (Reservation, bool, error) {
	res, ok, err := f.primary.Consume(ctx, tenantID, dailyCap)
	if err == nil {
		return res, ok, nil
	}
	if f.notify != nil {
		f.notify(tenantID, err)
	}
	res, ok = f.consumeLocal(tenantID, dailyCap)
	return res, ok, nil
}

func (f *FallbackQuota) consumeLocal(tenantID string, dailyCap int) (Reservation, bool) {
	now := f.now().In(f.loc)
	day := now.Format("2006-01-02")
	key := localKeyPrefix + quotaKey(tenantID, now)

	// Per-replica local cap = ceil(total cap / replicas); dailyCap <= 0 means unlimited.
	var localCap int64
	if dailyCap > 0 {
		localCap = int64(math.Ceil(float64(dailyCap) / float64(f.replicas)))
		if localCap < 1 {
			localCap = 1
		}
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	if day != f.day { // new day: discard the whole local ledger (refunds for old keys become harmless no-ops)
		f.day = day
		f.counts = make(map[string]int64)
	}

	cur := f.counts[key]
	res := Reservation{Key: key, Used: cur, ResetAt: nextMidnight(now)}
	if localCap > 0 && cur >= localCap {
		return res, false
	}
	cur++
	f.counts[key] = cur
	res.Used = cur
	return res, true
}

func (f *FallbackQuota) Refund(ctx context.Context, res Reservation) (int64, error) {
	if !strings.HasPrefix(res.Key, localKeyPrefix) {
		return f.primary.Refund(ctx, res)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if cur := f.counts[res.Key]; cur > 0 {
		f.counts[res.Key] = cur - 1
		return cur - 1, nil
	}
	return 0, nil
}
