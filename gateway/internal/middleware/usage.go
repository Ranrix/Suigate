package middleware

import (
	"time"

	"gateway/internal/router"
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

		// A successful response without usage usually means the upstream did not
		// return usage or the client disconnected before the final stream chunk.
		if billable && !cw.Found() && status < 400 {
			stream, _ := c.Get(StreamContextKey)
			includeUsage, _ := c.Get(IncludeUsageContextKey)
			loggerFromContext(c).Warn("usage missing from upstream response; recording 0 tokens",
				"model", model,
				"tenant", tenant.ID,
				"status", status,
				"stream", stream,
				"include_usage", includeUsage)
		}

		var cost int64
		if billable && pricer != nil {
			if pr, found := pricer.Price(model); found {
				cost = pr.Cost(tokens)
			} else {
				loggerFromContext(c).Warn("no price configured for model, cost recorded as 0", "model", model, "tenant", tenant.ID)
			}
		}
		mappingID := ""
		if value, exists := c.Get(ModelRouteContextKey); exists {
			if route, valid := value.(router.ModelRoute); valid {
				mappingID = route.ID
			}
		}

		sink.Record(usage.Record{
			RequestID:    requestIDOf(c),
			TenantID:     tenant.ID,
			APIKeyHash:   c.GetString(APIKeyHashContextKey),
			Model:        model,
			MappingID:    mappingID,
			Path:         c.Request.URL.Path,
			Status:       status,
			ErrorMessage: requestErrorMessage(status),
			Billable:     billable,
			InputTokens:  tokens.Input,
			OutputTokens: tokens.Output,
			CostMicro:    cost,
			LatencyMs:    int(time.Since(start).Milliseconds()),
			CreatedAt:    start,
		})
	}
}

func requestErrorMessage(status int) string {
	switch {
	case status < 400:
		return ""
	case status == 401:
		return "API Key 无效或缺失"
	case status == 403:
		return "请求无权访问"
	case status == 404:
		return "模型或上游接口不存在"
	case status == 429:
		return "请求频率或每日配额超限"
	case status == 502:
		return "上游服务不可用"
	case status == 504:
		return "上游服务响应超时"
	case status >= 500:
		return "网关或上游服务异常"
	default:
		return "上游拒绝请求，请检查请求参数"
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
