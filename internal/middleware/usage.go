package middleware

import (
	"time"

	"gateway/internal/usage"

	"github.com/gin-gonic/gin"
)

// ModelContextKey holds the request's model name, set by RoutingMiddleware
// (see routing.go).
const ModelContextKey = "gateway.model"

// UsageMiddleware records every call actually forwarded to a backend and
// prices it by tokens.
//
// Position: after Quota, before proxyHandler.
//   - Requests stopped by Auth/RateLimit/Routing/Quota never reach here and are
//     not recorded.
//   - Billing reuses shouldRefundQuota: 5xx responses are not billed, matching
//     the quota refund rules.
//
// Models missing from the price table are still recorded with their tokens and
// cost=0, with a warning: under-charging is preferred over blocking requests.
func UsageMiddleware(sink usage.Sink, pricer usage.Pricer) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenant, ok := tenantFromContext(c)
		if !ok || sink == nil {
			c.Next()
			return
		}

		start := time.Now()
		cw := usage.NewCaptureWriter(c.Writer)
		c.Writer = cw
		defer func() { c.Writer = cw.ResponseWriter }()

		c.Next()

		tokens := cw.Finish()
		status := c.Writer.Status()
		model := c.GetString(ModelContextKey)
		billable := !shouldRefundQuota(status)

		// A successful response without usage usually means the client
		// disconnected, the upstream does not return usage, or an OpenAI
		// streaming request explicitly disabled include_usage. Log at Debug to
		// help diagnose under-billing.
		if billable && !cw.Found() && status < 400 {
			loggerFromContext(c).Debug("no usage in response, recording 0 tokens",
				"model", model, "tenant", tenant.ID, "status", status)
		}

		var cost int64
		if billable && pricer != nil {
			if pr, found := pricer.Price(model); found {
				cost = pr.Cost(tokens)
			} else {
				loggerFromContext(c).Warn("no price configured for model, cost recorded as 0", "model", model, "tenant", tenant.ID)
			}
		}

		sink.Record(usage.Record{
			RequestID:    requestIDOf(c),
			TenantID:     tenant.ID,
			Model:        model,
			Status:       status,
			Billable:     billable,
			InputTokens:  tokens.Input,
			OutputTokens: tokens.Output,
			CostMicro:    cost,
			LatencyMs:    int(time.Since(start).Milliseconds()),
			CreatedAt:    start,
		})
	}
}

// requestIDOf returns the ID RequestIDMiddleware already wrote to the response
// header (already validated), without depending on the internal context key.
func requestIDOf(c *gin.Context) string {
	if id := c.Writer.Header().Get("X-Request-ID"); id != "" {
		return id
	}
	return c.GetHeader("X-Request-ID")
}
