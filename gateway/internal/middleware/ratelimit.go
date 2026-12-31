// Rate limiting middleware.
//
// Rate limiting controls the instantaneous request rate: when too many requests
// arrive at once, some of them are rejected. Verifying it requires concurrent
// requests; a sequential curl loop usually spaces requests further apart than
// the token refill interval, so no limiting is observed.
package middleware

import (
	"context"
	"net/http"
	"strconv"

	"gateway/internal/metrics"
	"gateway/internal/ratelimit"

	"github.com/gin-gonic/gin"
)

// RateLimiter is the interface the rate limiting middleware depends on (same
// approach as TenantLookup): the middleware only cares whether a request is
// allowed, not whether it is backed by a Redis token bucket or something else.
// This lets unit tests inject a fake without running Redis, and lets other
// algorithms (sliding window, leaky bucket) be swapped in by implementing it.
type RateLimiter interface {
	Allow(ctx context.Context, tenantID string, rps float64, burst int) (bool, error)
}

// RateLimitMiddleware applies a per-tenant token bucket rate limit.
//
// Accounting semantics: this counts requests, not successful requests. Requests
// for unknown models rejected by the routing middleware and requests rejected
// by quota still consume tokens. This is intentional: rate limiting protects
// the gateway's own processing capacity, and every request that reaches the
// gateway has already consumed capacity. The billing-related quota uses
// different semantics (see quota.go).
//
// Degradation: production should pass a ratelimit.FallbackLimiter (which falls
// back to a local token bucket when Redis fails), so a Redis outage means
// "allow per-replica share" rather than "allow everything". The fail-open
// branch below (err != nil) is only reached without such a fallback wrapper.
func RateLimitMiddleware(rl RateLimiter, m *metrics.Metrics) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenant, ok := tenantFromContext(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": "tenant not found in context, check middleware order",
			})
			return
		}

		allowed, err := rl.Allow(c.Request.Context(), tenant.ID, tenant.RPS, tenant.Burst)
		if err != nil {
			// Fail open: a Redis problem must not block traffic, but the event
			// must be traceable in logs. Warn level makes all degradation events
			// searchable for review; production should also alert on it, since
			// silent degradation is easy to miss for a long time.
			loggerFromContext(c).Warn("rate limit check failed, allowing request (fail-open)",
				"tenant", tenant.ID,
				"err", err,
			)
			c.Next()
			return
		}

		if !allowed {
			// The rejection rate is the key signal for scaling or adjusting limits.
			m.IncRateLimited(tenant.ID)
			// Retry-After lets clients back off instead of retrying aggressively
			// (retry storms make throttling worse).
			c.Header("Retry-After", strconv.Itoa(retryAfterForRate(tenant.RPS)))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "rate limit exceeded",
			})
			return
		}
		c.Next()
	}
}

// Compile-time assertions that *ratelimit.RedisLimiter and FallbackLimiter
// satisfy the interface above. If Allow's signature changes, this fails at
// compile time instead of when wiring in main.go.
var (
	_ RateLimiter = (*ratelimit.RedisLimiter)(nil)
	_ RateLimiter = (*ratelimit.FallbackLimiter)(nil)
)
