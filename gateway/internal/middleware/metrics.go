package middleware

import (
	"time"

	"gateway/internal/metrics"

	"github.com/gin-gonic/gin"
)

// MetricsPath is the metrics endpoint path. Requests to it are not counted.
const MetricsPath = "/metrics"

// MetricsMiddleware records in-flight count, status code and latency for each
// request.
//
// It sits at the front of the chain (right after RequestID) because:
//  1. latency must cover the whole chain, including all later middleware;
//  2. the status code is only final after handling, so the outermost layer
//     sees the final value.
//
// Known limitation: if a middleware panics, the panic skips the code after
// c.Next() here, so the request is not recorded by this middleware.
// RecoveryMiddleware records the 500 and the panic count in that case.
func MetricsMiddleware(m *metrics.Metrics) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Do not count the metrics endpoint itself:
		//  1. scrapes would keep inflight at 1, so the concurrency metric never
		//     returns to 0 and real peaks are masked by constant noise;
		//  2. scrape frequency (every 15s x replicas) is unrelated to business
		//     traffic and would skew QPS used for capacity planning.
		if c.Request.URL.Path == MetricsPath {
			c.Next()
			return
		}

		m.IncInflight()
		start := time.Now()

		// Use defer rather than code after c.Next(): this guarantees inflight is
		// decremented even on early return (e.g. Abort by another middleware);
		// otherwise the gauge would only ever grow.
		defer func() {
			m.DecInflight()
			m.ObserveRequest(c.Request.Method, c.Writer.Status(), time.Since(start).Seconds())
		}()

		c.Next()
	}
}
