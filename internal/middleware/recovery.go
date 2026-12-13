// Panic recovery middleware.
//
// In Go, an unrecovered panic in a goroutine crashes the whole process. The
// gateway is the single entry point for all requests, so a bug in one request
// (e.g. a nil pointer) would take down the gateway for every tenant, not just
// the request that panicked.
//
// Gin's built-in gin.Recovery() covers this, but a custom implementation allows
// a consistent JSON error response and structured logging, and can be tailored
// as needed.
package middleware

import (
	"errors"
	"net/http"
	"runtime/debug"

	"gateway/internal/metrics"

	"github.com/gin-gonic/gin"
)

// panicCounter is a dedicated interface rather than *metrics.Metrics: the
// middleware only needs to count panics, and a smaller dependency is easier to
// test (a fake implementation suffices).
type panicCounter interface {
	IncPanic()
}

// RecoveryMiddleware recovers panics in the rest of the handler chain to keep
// the process alive, returns a uniform 500 error, and logs the stack trace.
func RecoveryMiddleware(counter panicCounter) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// http.ErrAbortHandler is not a bug; it is net/http's signal to
				// abort the response. When streaming fails midway (client
				// disconnect, write timeout, upstream interruption),
				// httputil.ReverseProxy panics with http.ErrAbortHandler so
				// net/http drops the connection and the client knows the stream
				// was truncated.
				//
				// Swallowing it as a normal panic and responding cleanly would:
				//  1. inflate gateway_panics_total on every client disconnect,
				//     drowning real panic alerts;
				//  2. end the truncated stream with a normal chunked terminator,
				//     so the client treats partial output as complete.
				// So: log a Warn (not Error, no stack), do not count it as a
				// panic, and re-panic as-is.
				if e, ok := err.(error); ok && errors.Is(e, http.ErrAbortHandler) {
					loggerFromContext(c).Warn("response aborted during transfer",
						"method", c.Request.Method,
						"path", c.Request.URL.Path,
						"status", c.Writer.Status(),
						"bytes", c.Writer.Size(),
					)
					panic(err)
				}

				if counter != nil {
					counter.IncPanic()
				}

				// debug.Stack() provides the full call stack, the most important
				// information for diagnosing a panic. Put it in a single
				// structured log field rather than multi-line text, which log
				// platforms may truncate or split into multiple entries.
				loggerFromContext(c).Error("panic recovered",
					"error", err,
					"method", c.Request.Method,
					"path", c.Request.URL.Path,
					"stack", string(debug.Stack()),
				)

				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"error":      "internal server error",
					"request_id": requestIDFromContext(c),
				})
			}
		}()
		c.Next()
	}
}

// requestIDFromContext returns the request ID, or an empty string if absent
// (acceptable in both logs and responses).
func requestIDFromContext(c *gin.Context) string {
	if id, ok := c.Get(RequestIDContextKey); ok {
		if s, ok := id.(string); ok {
			return s
		}
	}
	return ""
}

// Compile-time assertion: *metrics.Metrics must satisfy panicCounter.
var _ panicCounter = (*metrics.Metrics)(nil)
