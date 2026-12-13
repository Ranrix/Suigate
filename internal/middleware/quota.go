// Quota middleware.
//
// Quota and rate limiting are independent mechanisms:
// - Rate limiting: how many requests may pass per second (instantaneous rate);
//   counts attempts.
// - Quota: how many calls are allowed per day (cumulative total); counts calls
//   that actually consumed backend capacity.
// A request must pass both checks to be allowed.
package middleware

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"gateway/internal/metrics"
	"gateway/internal/ratelimit"

	"github.com/gin-gonic/gin"
)

// QuotaTracker is the interface the quota middleware depends on (for
// testability and replaceability).
//
// It uses reserve + refund rather than Check + Consume because check-then-consume
// races under concurrency: two requests could both see "1 remaining" and both
// consume, letting an extra one through. Consume must therefore atomically
// deduct first; if the request then fails, Refund returns the unit.
//
// The Reservation returned by Consume records which key was charged, and must
// be passed back to Refund unchanged: refunds happen after the response and may
// cross midnight, so Refund must not guess the current day itself.
type QuotaTracker interface {
	Consume(ctx context.Context, tenantID string, dailyCap int) (ratelimit.Reservation, bool, error)
	Refund(ctx context.Context, res ratelimit.Reservation) (int64, error)
}

// refundTimeout bounds the duration of a refund. Refunds run after the response
// has been written, when the client may already be gone, so they must not hold
// a goroutine indefinitely.
const refundTimeout = 3 * time.Second

func QuotaMiddleware(qt QuotaTracker, m *metrics.Metrics) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenant, ok := tenantFromContext(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": "tenant not found in context, check middleware order",
			})
			return
		}

		reservation, allowed, err := qt.Consume(c.Request.Context(), tenant.ID, tenant.DailyCap)
		if err != nil {
			// Fail open: a quota check failure does not block the request, but
			// is logged for traceability. Trade-off: quota is usually tied to
			// billing; if quota equals paid allowance, fail-open means calls
			// beyond the paid allowance may pass during a Redis outage. Whether
			// that is acceptable is a business risk decision, not a technical one.
			//
			// The fail-open branch does not refund, since nothing was deducted.
			loggerFromContext(c).Warn("quota check failed, allowing request (fail-open)",
				"tenant", tenant.ID,
				"err", err,
			)
			c.Next()
			return
		}

		if !allowed {
			// Rejected requests are not counted in Redis (see
			// ratelimit/quota.go), so there is nothing to refund here either.
			m.IncQuotaRejected(tenant.ID)

			// Tell the caller how much remains and when it resets; without this
			// clients retry blindly, wasting their requests and the gateway's
			// rate limit tokens.
			setQuotaHeaders(c, tenant.DailyCap, int64(tenant.DailyCap))
			if s := secondsUntil(reservation.ResetAt, time.Now()); s > 0 {
				c.Header("Retry-After", strconv.Itoa(s))
			}
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "daily quota exceeded",
			})
			return
		}

		// Successful requests also report remaining quota, so callers can
		// throttle themselves before hitting 429.
		setQuotaHeaders(c, tenant.DailyCap, reservation.Used)

		c.Next()

		// The response has been written; decide on a refund from the final
		// status code. c.Writer.Status() now returns the status actually sent
		// to the client, including a 502 from the reverse proxy.
		if !shouldRefundQuota(c.Writer.Status()) {
			return
		}

		// c.Request.Context() must not be used here: it is tied to the client
		// connection and is canceled when the client disconnects (timeout,
		// Ctrl+C), which would fail the refund immediately, and "backend 5xx +
		// client gave up" is the most common case. context.WithoutCancel keeps
		// values such as the request ID but drops cancellation; combined with
		// our own timeout, the refund is reliable.
		refundCtx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), refundTimeout)
		defer cancel()

		// The refund uses a context detached from the request lifecycle, so use
		// the request logger explicitly; otherwise the log loses request_id.
		log := loggerFromContext(c)

		if _, err := qt.Refund(refundCtx, reservation); err != nil {
			// A failed refund means this call wrongly consumed quota, an
			// accounting issue needing manual attention: log at Error and count
			// it in a separate metric (result=failed) for alerting.
			m.IncQuotaRefund(false)
			log.Error("quota refund failed, the failed request will consume one unit of quota",
				"tenant", tenant.ID,
				"status", c.Writer.Status(),
				"quota_key", reservation.Key,
				"err", err,
			)
			return
		}

		m.IncQuotaRefund(true)
		log.Info("quota refunded",
			"tenant", tenant.ID,
			"status", c.Writer.Status(),
			"reason", "upstream or gateway error",
		)
	}
}

// setQuotaHeaders writes X-Quota-Limit / X-Quota-Remaining. Nothing is written
// for unlimited tenants (dailyCap <= 0).
func setQuotaHeaders(c *gin.Context, dailyCap int, used int64) {
	if dailyCap <= 0 {
		return
	}
	remaining := int64(dailyCap) - used
	if remaining < 0 {
		remaining = 0
	}
	c.Header("X-Quota-Limit", strconv.Itoa(dailyCap))
	c.Header("X-Quota-Remaining", strconv.FormatInt(remaining, 10))
}

// shouldRefundQuota reports whether a request with this final status code
// should have its quota refunded.
//
// Only failures of the gateway or upstream (5xx) are not counted:
//   - 2xx/3xx: handled normally, billed.
//   - 4xx: caller errors (bad parameters, unauthorized key); the request was
//     processed, so it is billed. Gateway-generated 400s (unknown model,
//     invalid body) and 404/405s (endpoint not whitelisted) never reach here,
//     as they are rejected before quota.
//   - 499 (client disconnected before the upstream responded): billed, no
//     refund. The upstream GPU has likely started computing; if cancel-right-
//     away were free, tenants could consume compute at zero cost. This is a
//     business decision; to refund instead, add 499 here.
//   - 5xx: 502 (Ollama/vLLM down), 504 (upstream timeout), 500 (gateway panic);
//     the tenant received no service and should not pay for the call.
func shouldRefundQuota(status int) bool {
	return status >= http.StatusInternalServerError
}

var (
	_ QuotaTracker = (*ratelimit.RedisQuotaTracker)(nil)
	_ QuotaTracker = (*ratelimit.FallbackQuota)(nil)
)
