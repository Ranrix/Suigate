// This file assembles the HTTP engine: routes and the middleware chain.
//
// It lives in its own file and function rather than in main() because the
// middleware order is itself an important business contract (it determines
// what counts as a billable call), and keeping it inside main() would make it untestable.
// With buildEngine extracted, engine_test.go can verify the order using fakes,
// without real Redis / PostgreSQL / model backends.
package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"gateway/internal/health"
	"gateway/internal/logger"
	"gateway/internal/metrics"
	"gateway/internal/middleware"
	"gateway/internal/proxy"
	"gateway/internal/router"
	"gateway/internal/usage"

	"github.com/gin-gonic/gin"
)

// HealthProber is the interface the readiness probe depends on; *health.Prober satisfies it.
// It is an interface so tests can inject a controllable fake prober (e.g. "always unhealthy").
type HealthProber interface {
	Run(ctx context.Context) ([]health.Result, bool)
}

// engineDeps holds every dependency needed to assemble the engine; fields are interfaces or ready-made objects.
type engineDeps struct {
	tenantStore  middleware.TenantLookup
	rateLimiter  middleware.RateLimiter
	quotaTracker middleware.QuotaTracker
	modelRouter  *router.Router
	proxyPool    *proxy.Pool
	metrics      *metrics.Metrics
	prober       HealthProber
	maxBodyBytes int64

	endpoints      *router.EndpointPolicy // allowlist of exposed endpoints; nil = router.DefaultEndpointPolicy()
	trustedProxies []string               // trusted proxy IPs/CIDRs; empty = trust no proxies

	drainer         *health.Drainer // set to draining during graceful shutdown; nil = never drains (tests)
	streamWriteIdle time.Duration   // rolling write timeout for streaming responses; 0 = disabled
	maxStream       time.Duration   // maximum total duration of a single stream; 0 = unlimited

	usageSink usage.Sink // nil disables billing (keeps older tests unchanged)
	pricer    usage.Pricer
}

// buildEngine creates the gin engine and registers all routes and middleware.
func buildEngine(deps engineDeps) *gin.Engine {
	// gin.New() instead of gin.Default(): Default adds gin's built-in Logger and
	// Recovery, but we provide our own equivalents (with custom formatting),
	// so New() avoids logging everything twice.
	r := gin.New()

	// By default gin trusts all proxies, so any client can spoof ClientIP() via X-Forwarded-For.
	// Restrict it explicitly. Addresses are already validated in config.validate; a panic here
	// means the caller passed invalid data.
	if err := r.SetTrustedProxies(deps.trustedProxies); err != nil {
		panic(fmt.Errorf("invalid trusted_proxies (should have been rejected during config validation): %w", err))
	}

	endpoints := deps.endpoints
	if endpoints == nil {
		endpoints = router.DefaultEndpointPolicy()
	}

	// Global middleware: applies to all routes, including health checks.
	//
	// Order matters; read before changing:
	//   RequestID first: all subsequent logs rely on it for request_id.
	//   Recovery second: it must wrap all later middleware and handlers so that
	//             panics, even in our own logging code, are caught.
	//             A panic skips the Metrics/Logging epilogues, so Recovery
	//             records the 500 and the panic count itself.
	//   Metrics third: latency measurement covers every later stage.
	//   Logging fourth: writes the access log after handling, so it sees the final status code.
	r.Use(
		middleware.RequestIDMiddleware(),
		middleware.RecoveryMiddleware(deps.metrics),
		middleware.MetricsMiddleware(deps.metrics),
		middleware.LoggingMiddleware(),
	)

	// Liveness probe: answers only "is the process alive".
	// It deliberately does **not** check Redis/PostgreSQL: if a dependency blip failed liveness,
	// K8s would restart all replicas at once, amplifying one dependency failure into a full outage.
	// Liveness checks must be light, fast, and depend only on the process's own state.
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Readiness probe: answers "can this instance take traffic now".
	// Returns 503 when a dependency is unavailable, so the load balancer removes the
	// instance (without restarting it) and re-adds it once dependencies recover.
	r.GET("/readyz", func(c *gin.Context) {
		if deps.drainer.Draining() {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "draining"})
			return
		}

		results, healthy := deps.prober.Run(c.Request.Context())

		if !healthy {
			// The failure should identify which dependency is down. This endpoint is normally
			// reachable only internally (K8s kubelet / monitoring); do not expose details publicly.
			logger.FromContext(c.Request.Context()).Warn("readiness probe failed",
				"checks", len(results),
			)
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status": "unavailable",
				"checks": results,
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"checks": results,
		})
	})

	// Metrics endpoint for Prometheus scraping.
	// Do not expose publicly either: it contains operational data such as tenant IDs and
	// traffic volumes that an attacker could use to infer capacity headroom.
	r.GET(middleware.MetricsPath, gin.WrapH(deps.metrics.Handler()))

	// Protected API route groups: only requests under /api/* and /v1/* go through
	// auth/rate limiting/quota/routing. Route groups scope the middleware chain so that
	// health probes are not required to carry an API key.
	// The order is deliberate; read this before changing it:
	//
	//   1. Auth      Must come first: identify the caller so rate limiting/quota have a tenant.
	//                Fails closed (reject), since allowing through would open a backdoor for everyone.
	//   2. RateLimit Placed before reading the body: the token bucket is cheap (no DB lookup),
	//                so it absorbs traffic spikes before oversized/garbage bodies are parsed.
	//                It counts per request, so requests rejected later by Routing still
	//                consume tokens; this is intentional, as it protects the gateway's own capacity.
	//   2.5 Endpoint Endpoint allowlist: only explicitly listed inference endpoints pass
	//                (see router/endpoints.go); admin endpoints such as /api/pull and /api/delete
	//                return 404. Placed after RateLimit so path scanning with a valid key is
	//                still rate limited, and before Routing/Quota so rejected requests neither
	//                read the body nor consume quota.
	//   3. Routing   Parses the model from the body to select the backend. Placed before quota so
	//                requests that never reach a backend (unknown model, non-JSON body)
	//                do not consume quota.
	//   4. Quota     Placed right before forwarding, using "reserve first, refund on forward failure"
	//                (see the refund logic in middleware/quota.go), so upstream 5xx errors
	//                do not count against the tenant's daily quota.
	api := r.Group("/api")

	apiChain := []gin.HandlerFunc{
		middleware.AuthMiddleware(deps.tenantStore, deps.metrics),
		middleware.RateLimitMiddleware(deps.rateLimiter, deps.metrics),
		middleware.EndpointMiddleware(endpoints),
		middleware.RoutingMiddleware(deps.modelRouter, deps.maxBodyBytes),
		middleware.QuotaMiddleware(deps.quotaTracker, deps.metrics),
		middleware.UsageMiddleware(deps.usageSink, deps.pricer),
	}
	proxy := proxyHandler(deps.proxyPool, deps.streamWriteIdle, deps.maxStream)

	api = r.Group("/api", apiChain...)
	api.Any("/*path", proxy)

	v1 := r.Group("/v1", apiChain...) // OpenAI-compatible paths
	v1.Any("/*path", proxy)

	return r
}

// proxyHandler is the final forwarding handler: it takes the backend address resolved by
// the routing middleware from the context and forwards the request via the matching ReverseProxy.
func proxyHandler(pool *proxy.Pool, streamWriteIdle, maxStream time.Duration) gin.HandlerFunc {
	var warnOnce sync.Once // log the "protection inactive" warning only once instead of on every request

	return func(c *gin.Context) {
		backendVal, ok := c.Get(middleware.BackendContextKey)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "backend not resolved, check middleware order",
			})
			return
		}
		backend, ok := backendVal.(string)
		if !ok || backend == "" {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "backend in context has unexpected type",
			})
			return
		}
		var route router.ModelRoute
		if value, exists := c.Get(middleware.ModelRouteContextKey); exists {
			if resolved, valid := value.(router.ModelRoute); valid {
				route = resolved
			}
		}

		rp, err := pool.Get(backend)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "invalid backend configuration",
			})
			return
		}

		logger.FromContext(c.Request.Context()).Debug("forwarding to model backend",
			"backend", backend,
			"path", c.Request.URL.Path,
		)

		// Use a rolling write timeout instead of http.Server.WriteTimeout (see proxy/stream.go).
		var w http.ResponseWriter = c.Writer
		if streamWriteIdle > 0 || maxStream > 0 {
			dw := proxy.NewDeadlineWriter(c.Writer, streamWriteIdle, maxStream)
			w = dw
			defer func() {
				if dw.Unsupported() {
					warnOnce.Do(func() {
						logger.FromContext(c.Request.Context()).Warn(
							"underlying ResponseWriter does not support write deadlines; streaming write timeout protection is inactive. " +
								"Check the gin version and whether any middleware wraps ResponseWriter without implementing Unwrap")
					})
				}
			}()
		}

		outbound := c.Request
		if route.PathPrefix != "" {
			outbound = c.Request.Clone(c.Request.Context())
			prefix := strings.TrimRight(route.PathPrefix, "/")
			if prefix != "" && outbound.URL.Path != prefix && !strings.HasPrefix(outbound.URL.Path, prefix+"/") {
				outbound.URL.Path = prefix + "/" + strings.TrimLeft(outbound.URL.Path, "/")
				outbound.URL.RawPath = ""
			}
		}
		if route.Authorization != "" {
			outbound = outbound.Clone(proxy.WithRequestAuthorization(outbound.Context(), route.Authorization))
		}
		rp.ServeHTTP(w, outbound)
	}
}
