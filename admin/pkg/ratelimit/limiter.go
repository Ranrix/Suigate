package ratelimit

import (
	"context"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

var fixedWindowScript = redis.NewScript(`
local current = redis.call("INCR", KEYS[1])
if current == 1 then
  redis.call("PEXPIRE", KEYS[1], ARGV[1])
end
return current
`)

type localEntry struct {
	count int
	reset time.Time
}

// Limiter uses Redis for multi-instance enforcement and falls back to process-local counters.
type Limiter struct {
	redis *redis.Client
	mu    sync.Mutex
	local map[string]localEntry
	now   func() time.Time
}

func New(client *redis.Client) *Limiter {
	return &Limiter{redis: client, local: make(map[string]localEntry), now: time.Now}
}

func (l *Limiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, time.Duration) {
	if limit <= 0 || window <= 0 {
		return true, 0
	}
	if l.redis != nil {
		redisKey := "admin:ratelimit:" + key
		count, err := fixedWindowScript.Run(ctx, l.redis, []string{redisKey}, window.Milliseconds()).Int64()
		if err == nil {
			if count <= int64(limit) {
				return true, 0
			}
			ttl, ttlErr := l.redis.PTTL(ctx, redisKey).Result()
			if ttlErr != nil || ttl <= 0 {
				ttl = window
			}
			return false, ttl
		}
	}
	return l.allowLocal(key, limit, window)
}

func (l *Limiter) allowLocal(key string, limit int, window time.Duration) (bool, time.Duration) {
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()
	entry, ok := l.local[key]
	if !ok || !now.Before(entry.reset) {
		entry = localEntry{reset: now.Add(window)}
	}
	entry.count++
	l.local[key] = entry
	if len(l.local) > 1024 {
		for candidate, value := range l.local {
			if !now.Before(value.reset) {
				delete(l.local, candidate)
			}
		}
	}
	if entry.count <= limit {
		return true, 0
	}
	return false, entry.reset.Sub(now)
}
