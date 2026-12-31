// Request logging.
//
// A gateway needs request logs: when a tenant reports slow requests or
// unexplained throttling, the logs must show which tenant, when, what was
// requested, how long it took, and what status was returned.
//
// This uses the standard library log/slog (structured logging). Compared to
// fmt.Printf:
//   - fields are structured, so log platforms can search and aggregate by
//     request_id / tenant / status;
//   - levels allow production to keep warn and above while local runs use debug;
//   - every entry automatically carries the request's request_id (see
//     RequestIDMiddleware).
package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"time"

	"gateway/internal/logger"

	"github.com/gin-gonic/gin"
)

// RequestIDMiddleware assigns a unique trace ID to each request.
//
// It does two things:
//  1. Reuses the caller's X-Request-ID when present, so upstream and downstream
//     share one ID and the call chain can be correlated across log systems.
//  2. Attaches the ID to the gin context (for middleware) and to the logger in
//     the request context (for lower-level packages such as pgstore and
//     ratelimit that do not know about gin).
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := sanitizeRequestID(c.GetHeader("X-Request-ID"))
		if requestID == "" {
			requestID = newRequestID()
		}

		c.Set(RequestIDContextKey, requestID)
		c.Header("X-Request-ID", requestID) // echo back so callers can reference it when troubleshooting

		requestLogger := logger.FromContext(c.Request.Context()).With("request_id", requestID)
		c.Set(LoggerContextKey, requestLogger)
		c.Request = c.Request.WithContext(logger.IntoContext(c.Request.Context(), requestLogger))

		c.Next()
	}
}

// newRequestID generates a random ID. Production systems typically use a UUID
// library or distributed tracing (e.g. OpenTelemetry); a random hex string
// avoids an extra dependency here.
func newRequestID() string {
	buf := make([]byte, 8)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

// sanitizeRequestID validates a caller-supplied X-Request-ID.
//
// The value is written verbatim to logs and response headers, so it must be
// validated rather than passed through. Without limits, a caller could send a
// multi-KB string to bloat logs, or embed newlines to **forge extra log
// entries** (log injection), a practical attack that undermines security
// auditing.
func sanitizeRequestID(id string) string {
	const maxLen = 64
	if id == "" || len(id) > maxLen {
		return ""
	}
	for i := 0; i < len(id); i++ {
		switch ch := id[i]; {
		case ch >= 'a' && ch <= 'z', ch >= 'A' && ch <= 'Z', ch >= '0' && ch <= '9':
		case ch == '-', ch == '_', ch == '.', ch == ':': // ':' allows formats like "trace:span"
		default:
			return "" // any other character: discard and generate a new one
		}
	}
	return id
}

// LoggingMiddleware logs key request information.
//
// It runs before auth, so tenant info may be absent. The level is chosen by
// status code: 5xx is Error (alertable), 4xx is Warn (usually caller errors),
// everything else is Info, so subscribing to errors surfaces real problems.
func LoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next() // run the whole chain first so the final status code is available

		status := c.Writer.Status()
		attrs := []any{
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", status,
			"latency_ms", float64(time.Since(start).Microseconds()) / 1000,
			"client_ip", c.ClientIP(),
		}
		if size := c.Writer.Size(); size >= 0 {
			attrs = append(attrs, "bytes", size)
		}
		if tenant, ok := tenantFromContext(c); ok {
			attrs = append(attrs, "tenant", tenant.ID)
		}
		if len(c.Errors) > 0 {
			attrs = append(attrs, "errors", c.Errors.String())
		}

		l := loggerFromContext(c)
		switch {
		case status >= 500:
			l.Error("request", attrs...)
		case status >= 400:
			l.Warn("request", attrs...)
		default:
			l.Info("request", attrs...)
		}
	}
}
