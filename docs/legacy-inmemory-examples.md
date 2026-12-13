# Archived in-memory implementations (reference only, not compiled)

The three files below are the single-process, in-memory implementations of
authentication, rate limiting, and quota, retired after the move to shared
state in Redis. They are kept for comparing the in-memory and Redis versions;
they are not compiled and can be safely ignored.

## internal/middleware/auth.go (in-memory)

```go
// Authentication middleware.
//
// This validates an API key, not a JWT.
//   - JWT suits identity verification: the token carries its own signature and can be verified without a lookup.
//   - API keys suit configuration lookup: the gateway needs the tenant's rate-limit/quota parameters,
//     which are dynamic data that cannot be derived from a token and must be looked up.
//
// The two are complementary tools that solve different problems.
package middleware

import (
	"net/http"
	"strings"

	"gateway/internal/auth"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware validates the API key in the request header and stores the matching tenant in the context.
// If the key is missing, malformed, or unknown, it responds 401 and aborts further handling (c.Abort*).
func AuthMiddleware(store *auth.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "missing or malformed authorization header",
			})
			return
		}

		key := strings.TrimPrefix(header, "Bearer ")
		tenant, ok := store.Lookup(key)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid api key",
			})
			return
		}

		c.Set(TenantContextKey, tenant)
		c.Next()
	}
}
```

## internal/middleware/ratelimit.go (in-memory)

```go
// Rate limiting.
//
// Rate limiting controls instantaneous throughput: excess requests arriving at the same moment are rejected.
// Verifying it requires concurrent requests; a sequential curl loop usually spaces requests
// further apart than the token refill interval, so no limiting is observed.
package middleware

import (
	"net/http"
	"sync"

	"gateway/internal/auth"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// RateLimiter keeps an independent token bucket per tenant ID, isolating limits per API key.
type RateLimiter struct {
	mu       sync.Mutex
	limiters map[string]*rate.Limiter
}

func NewRateLimiter() *RateLimiter {
	return &RateLimiter{limiters: make(map[string]*rate.Limiter)}
}

// getLimiter lazily creates a tenant's token bucket on first sight and reuses it afterwards
// (creating a new bucket per request would make rate limiting ineffective).
func (rl *RateLimiter) getLimiter(tenantID string, rps float64, burst int) *rate.Limiter {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	if lim, ok := rl.limiters[tenantID]; ok {
		return lim
	}
	lim := rate.NewLimiter(rate.Limit(rps), burst)
	rl.limiters[tenantID] = lim
	return lim
}

func RateLimitMiddleware(rl *RateLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantVal, ok := c.Get(TenantContextKey)
		if !ok {
			// Should not happen because AuthMiddleware must run first,
			// but handle it explicitly as a defensive measure.
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": "tenant not found in context, check middleware order",
			})
			return
		}
		tenant := tenantVal.(*auth.Tenant)

		lim := rl.getLimiter(tenant.ID, tenant.RPS, tenant.Burst)
		if !lim.Allow() {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "rate limit exceeded",
			})
			return
		}
		c.Next()
	}
}
```

## internal/middleware/quota.go (in-memory)

```go
// Quota.
//
// Quota and rate limiting are independent mechanisms:
// - Rate limit: how many requests may pass per second (instantaneous rate)
// - Quota: how many requests may be made per day (cumulative total)
// A request must pass both checks to be allowed.
package middleware

import (
	"net/http"
	"sync"
	"time"

	"gateway/internal/auth"

	"github.com/gin-gonic/gin"
)

type quotaEntry struct {
	count     int
	resetDate string // format "2006-01-02" (Go's reference-time layout, not an arbitrary date)
}

// QuotaTracker records each tenant's usage for the current day and resets it when the date changes.
type QuotaTracker struct {
	mu      sync.Mutex
	entries map[string]*quotaEntry
}

func NewQuotaTracker() *QuotaTracker {
	return &QuotaTracker{entries: make(map[string]*quotaEntry)}
}

// consume attempts to use one unit of quota; returns true on success, false when exhausted.
func (q *QuotaTracker) consume(tenantID string, dailyCap int) bool {
	q.mu.Lock()
	defer q.mu.Unlock()

	today := time.Now().Format("2006-01-02")
	e, ok := q.entries[tenantID]
	if !ok || e.resetDate != today {
		// Lazy reset instead of a scheduled job: the date is checked and the counter
		// reset only when the tenant makes a new request. This avoids a background
		// goroutine, but entries for tenants with no requests stay in memory.
		// With many tenants, a periodic cleanup task can prevent gradual memory growth.
		e = &quotaEntry{count: 0, resetDate: today}
		q.entries[tenantID] = e
	}
	if e.count >= dailyCap {
		return false
	}
	e.count++
	return true
}

func QuotaMiddleware(q *QuotaTracker) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantVal, ok := c.Get(TenantContextKey)
		if !ok {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": "tenant not found in context, check middleware order",
			})
			return
		}
		tenant := tenantVal.(*auth.Tenant)

		if !q.consume(tenant.ID, tenant.DailyCap) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "daily quota exceeded",
			})
			return
		}
		c.Next()
	}
}
```
