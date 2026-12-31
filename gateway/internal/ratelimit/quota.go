// Redis implementation of quotas (cumulative daily call counts).
//
// Key properties of this implementation:
//  1. "Check + deduct + set expiry" are combined into a single Lua script that runs atomically on Redis;
//  2. Rejected requests do not increment the counter (incrementing before comparing would let rejected
//     requests keep pushing the count up, so later refunds for failures would nominally succeed while
//     the quota remained exhausted);
//  3. Consume returns a Reservation (the key that was charged) and Refund uses it, so a refund that
//     crosses midnight is not applied to the new day's key;
//  4. Dates and expiry are computed in a configured time zone (UTC by default), so replicas with
//     different machine time zones do not keep separate ledgers.
package ratelimit

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// consumeScript atomically: reads the current value -> checks the cap -> increments -> ensures the key has an expiry.
//
// ARGV[1] = dailyCap; <= 0 means unlimited (still counted, so today's usage can be reported)
// ARGV[2] = absolute expiry time (unix seconds)
//
// Returns {allowed (1/0), current count}. The count is unchanged when rejected.
//
// Why EXPIREAT is set when "cur == 1 or TTL < 0":
//   - cur == 1: the key was just created and needs an expiry;
//   - TTL < 0: the key exists without an expiry (e.g. a process crashed between INCR and EXPIRE,
//     leaving a key that never expires); fixing it here makes the scheme self-healing.
const consumeScript = `
local key = KEYS[1]
local cap = tonumber(ARGV[1])
local expireAt = tonumber(ARGV[2])

local cur = tonumber(redis.call("GET", key) or "0")
if cap > 0 and cur >= cap then
    return {0, cur}
end

cur = redis.call("INCR", key)
if cur == 1 or redis.call("TTL", key) < 0 then
    redis.call("EXPIREAT", key, expireAt)
end
return {1, cur}
`

// refundScript returns one reservation: DECR only if the key exists and is > 0.
//
// Compared with "DECR first, then SET 0 + EXPIREAT if negative":
//   - if the key is missing, nothing is touched, so no new key (and no never-expiring stale key) is created;
//   - the check and DECR run in the same script, so there is no race window where a key is
//     decremented to -1 and then incremented back to 0 by another request;
//   - DECR does not change the existing TTL, so the expiry is preserved.
const refundScript = `
local cur = tonumber(redis.call("GET", KEYS[1]) or "0")
if cur > 0 then
    return redis.call("DECR", KEYS[1])
end
return 0
`

// expireGrace is extra buffer kept beyond the next midnight.
// The key name already contains the date and is never reused the next day, so keeping it a bit
// longer has no side effects. It ensures that a request started at 23:59:59 that fails at
// 00:00:05 can still be refunded because the key still exists.
const expireGrace = time.Hour

// Reservation records where a successful reservation was charged; pass it back unchanged when refunding.
type Reservation struct {
	Key     string    // Redis key charged by this reservation (includes tenant and date)
	Used    int64     // Today's cumulative usage after this charge (inclusive)
	ResetAt time.Time // When today's quota resets (next midnight); used for the 429 Retry-After
}

// QuotaOption customizes tracker behavior at construction time.
type QuotaOption func(*RedisQuotaTracker)

// WithQuotaLocation sets the time zone that defines day boundaries. Defaults to UTC.
// To settle quotas on a tenant's local calendar day (e.g. Beijing time), pass time.LoadLocation("Asia/Shanghai").
// All replicas in a cluster must use the same time zone; otherwise they will write to different keys.
func WithQuotaLocation(loc *time.Location) QuotaOption {
	return func(q *RedisQuotaTracker) {
		if loc != nil {
			q.loc = loc
		}
	}
}

// WithQuotaClock injects a clock, mainly for tests (e.g. simulating midnight rollover).
func WithQuotaClock(now func() time.Time) QuotaOption {
	return func(q *RedisQuotaTracker) {
		if now != nil {
			q.now = now
		}
	}
}

type RedisQuotaTracker struct {
	client  *redis.Client
	consume *redis.Script
	refund  *redis.Script
	now     func() time.Time
	loc     *time.Location
}

func NewRedisQuotaTracker(client *redis.Client, opts ...QuotaOption) *RedisQuotaTracker {
	qt := &RedisQuotaTracker{
		client:  client,
		consume: redis.NewScript(consumeScript),
		refund:  redis.NewScript(refundScript),
		now:     time.Now,
		loc:     time.UTC,
	}
	for _, opt := range opts {
		opt(qt)
	}
	return qt
}

// quotaKey builds the per-tenant, per-date Redis key. t must already be in the quota time zone.
func quotaKey(tenantID string, t time.Time) string {
	return fmt.Sprintf("quota:%s:%s", tenantID, t.Format("2006-01-02"))
}

// nextMidnight returns the next midnight after t's calendar day (in t's location).
func nextMidnight(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d+1, 0, 0, 0, 0, t.Location())
}

// Consume attempts to reserve one unit of today's quota for the tenant.
//
// dailyCap <= 0 means unlimited: always allowed, but still counted.
// The returned Reservation should only be refunded when (allowed == true, err == nil);
// on error or rejection nothing was charged and callers must not refund.
func (qt *RedisQuotaTracker) Consume(ctx context.Context, tenantID string, dailyCap int) (Reservation, bool, error) {
	now := qt.now().In(qt.loc)
	reset := nextMidnight(now)
	res := Reservation{Key: quotaKey(tenantID, now), ResetAt: reset}
	expireAt := reset.Add(expireGrace).Unix()

	out, err := qt.consume.Run(ctx, qt.client, []string{res.Key}, dailyCap, expireAt).Slice()
	if err != nil {
		return Reservation{}, false, fmt.Errorf("failed to count quota: %w", err)
	}
	if len(out) != 2 {
		return Reservation{}, false, fmt.Errorf("quota script returned unexpected length: %d", len(out))
	}
	allowed, ok1 := out[0].(int64)
	used, ok2 := out[1].(int64)
	if !ok1 || !ok2 {
		return Reservation{}, false, fmt.Errorf("quota script returned unexpected types: %T, %T", out[0], out[1])
	}

	res.Used = used
	return res, allowed == 1, nil
}

// Refund returns one reservation, for cases where the reservation succeeded but the request ultimately failed (5xx).
//
// This does not bypass the quota: it only returns this single reservation, the count never goes
// below 0, and each failure is refunded exactly once, so the ledger stays balanced. An empty
// Reservation is a no-op.
func (qt *RedisQuotaTracker) Refund(ctx context.Context, res Reservation) (int64, error) {
	if res.Key == "" {
		return 0, nil
	}
	left, err := qt.refund.Run(ctx, qt.client, []string{res.Key}).Int64()
	if err != nil {
		return 0, fmt.Errorf("failed to refund quota: %w", err)
	}
	return left, nil
}

// Usage returns the quota a tenant has used today.
func (qt *RedisQuotaTracker) Usage(ctx context.Context, tenantID string) (int64, error) {
	key := quotaKey(tenantID, qt.now().In(qt.loc))

	val, err := qt.client.Get(ctx, key).Int64()
	if err == redis.Nil {
		return 0, nil // no requests yet today, usage is 0
	}
	if err != nil {
		return 0, fmt.Errorf("failed to query quota usage: %w", err)
	}
	return val, nil
}
