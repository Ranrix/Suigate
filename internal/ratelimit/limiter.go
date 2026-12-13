// Package ratelimit provides Redis-backed distributed rate limiting and quotas.
//
// Why Redis instead of an in-memory implementation:
// An in-memory map[tenantID]*rate.Limiter only works within a single process.
// With multiple gateway replicas (e.g. replicas: 3 in k8s), each replica keeps
// its own independent token bucket. A tenant's requests may be load-balanced
// across all replicas, each of which believes the tenant still has capacity,
// while the combined traffic has already exceeded the limit.
// Redis is external storage shared by all replicas, so keeping a single copy of
// the limiter state there guarantees consistent decisions regardless of which
// replica handles a request.
package ratelimit

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// tokenBucketScript uses a Lua script to atomically run the full sequence
// "read tokens -> refill by elapsed time -> check -> deduct -> write back" on Redis.
//
// Atomicity: splitting this into separate HMGET and HMSET calls from Go would
// open a race window in which two concurrent requests both read "1 token left"
// and both pass. Lua scripts execute atomically on Redis's single thread,
// eliminating this class of race.
//
// Clock source: time comes from Redis (TIME command), not the gateway's local
// clock. Clocks across replicas always drift (NTP jitter, VM pauses), and drift
// translates directly into over- or under-refilling. Using Redis's single clock
// makes refill depend only on the real elapsed interval.
// (Since Redis 5, scripts are replicated by effects by default, so calling TIME
// before writing is safe.)
const tokenBucketScript = `
local key = KEYS[1]
local rate = tonumber(ARGV[1])       -- refill rate per second (RPS)
local burst = tonumber(ARGV[2])      -- bucket capacity (Burst)
local requested = 1

local t = redis.call("TIME")
local now = tonumber(t[1]) + tonumber(t[2]) / 1000000

local bucket = redis.call("HMGET", key, "tokens", "last_refill")
local tokens = tonumber(bucket[1])
local last_refill = tonumber(bucket[2])

-- First time seeing this tenant: the bucket starts full
if tokens == nil then
    tokens = burst
    last_refill = now
end

-- Refill linearly by elapsed time, capped at bucket capacity
local elapsed = now - last_refill
if elapsed < 0 then elapsed = 0 end
tokens = math.min(burst, tokens + elapsed * rate)

local allowed = 0
if tokens >= requested then
    tokens = tokens - requested
    allowed = 1
end

redis.call("HSET", key, "tokens", string.format("%.6f", tokens), "last_refill", string.format("%.6f", now))

-- Let the key expire after a period of inactivity so idle tenants don't leave stale keys.
-- The TTL must cover at least 2x the time to refill an empty bucket; otherwise a
-- low-rps tenant's key could expire before the bucket refills, granting a free full bucket.
local ttl = 3600
if rate > 0 then ttl = math.max(ttl, math.ceil(burst / rate) * 2) end
redis.call("EXPIRE", key, ttl)

return allowed
`

// RedisLimiter is the Redis implementation of the rate limiter, replacing the in-memory RateLimiter.
type RedisLimiter struct {
	client *redis.Client
	script *redis.Script
}

func NewRedisLimiter(client *redis.Client) *RedisLimiter {
	return &RedisLimiter{
		client: client,
		script: redis.NewScript(tokenBucketScript),
	}
}

// Allow reports whether the tenant's current request is permitted.
// Returns: (allowed, Redis-level error).
// Callers must handle "Redis error" and "rate limited" as distinct cases;
// see FallbackLimiter and the degradation policy in middleware/ratelimit.go.
func (rl *RedisLimiter) Allow(ctx context.Context, tenantID string, rps float64, burst int) (bool, error) {
	key := fmt.Sprintf("ratelimit:%s", tenantID)

	result, err := rl.script.Run(ctx, rl.client, []string{key}, rps, burst).Result()
	if err != nil {
		return false, fmt.Errorf("failed to run rate limit Lua script: %w", err)
	}

	allowed, ok := result.(int64)
	if !ok {
		return false, fmt.Errorf("rate limit script returned unexpected type: %T", result)
	}
	return allowed == 1, nil
}
