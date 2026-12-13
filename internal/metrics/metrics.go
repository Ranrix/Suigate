// Package metrics exposes gateway runtime metrics (the /metrics endpoint) for Prometheus.
//
// The four most important signal types for the gateway:
//  1. Request volume and status code distribution (requests_total): the first thing to check during incidents.
//  2. Latency distribution (request_duration_seconds): streaming requests differ greatly from regular API calls.
//  3. Rate-limit and quota rejections: distinguish "too many users" from "downstream is down".
//  4. Authentication failures: reveal key scanning or misconfigured keys.
//
// On label cardinality: the number of label value combinations determines the number of
// time series, each of which consumes server memory. Therefore there is deliberately **no
// path label**: /api/* paths vary widely and would cause a cardinality explosion. Tenant
// labels are only used on low-frequency, bounded metrics such as rejections (the number of
// tenants is controlled).
package metrics

import (
	"net/http"
	"strconv"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// latencyBuckets are the latency histogram buckets.
// The default prometheus.DefBuckets tops out at 10 seconds, while an LLM generation often
// takes tens of seconds; the defaults would put most requests into +Inf and hide the distribution.
var latencyBuckets = []float64{0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30, 60, 120, 300}

// namespace is the common prefix for all metrics, making it easy to filter by gateway_* in Prometheus.
const namespace = "gateway"

// Metrics holds all metrics and a dedicated registry.
//
// A private registry is used instead of prometheus.MustRegister on the global default
// registry: the global registry is process-wide shared state, so a metric with the same
// name registered in some package's init, or constructing Metrics repeatedly in tests,
// causes a duplicate-registration panic. With a private registry, any number of instances
// can be created and tests stay isolated.
type Metrics struct {
	registry *prometheus.Registry

	requestsTotal   *prometheus.CounterVec
	requestDuration *prometheus.HistogramVec
	inflight        prometheus.Gauge
	panics          prometheus.Counter
	authFailures    *prometheus.CounterVec
	rateLimited     *prometheus.CounterVec
	quotaRejected   *prometheus.CounterVec
	quotaRefunds    *prometheus.CounterVec

	redisFallback *prometheus.CounterVec

	usageDropped prometheus.Counter
	usageFailed  prometheus.Counter
}

// New creates the metric set and registers Go runtime and process metrics
// (goroutines, GC, memory, file descriptors, etc.), which are useful for diagnosing leaks.
func New() *Metrics {
	registry := prometheus.NewRegistry()

	m := &Metrics{
		registry: registry,

		requestsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "requests_total",
			Help:      "Total requests by HTTP method and response status code",
		}, []string{"method", "status"}),

		requestDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: namespace,
			Name:      "request_duration_seconds",
			Help:      "Request processing time in seconds, including streaming responses until fully written",
			Buckets:   latencyBuckets,
		}, []string{"method", "status"}),

		inflight: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "inflight_requests",
			Help:      "Number of requests currently in flight (including long-lived streaming requests)",
		}),

		panics: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "panics_total",
			Help:      "Number of panics caught by the Recovery middleware",
		}),

		authFailures: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "auth_failures_total",
			Help:      "Authentication failures by reason (missing_token / invalid_key / store_unavailable)",
		}, []string{"reason"}),

		rateLimited: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "rate_limited_total",
			Help:      "Requests rejected by the token bucket rate limiter (by tenant)",
		}, []string{"tenant"}),

		quotaRejected: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "quota_rejected_total",
			Help:      "Requests rejected because the daily quota is exhausted (by tenant)",
		}, []string{"tenant"}),

		quotaRefunds: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "quota_refunds_total",
			Help:      "Quota refunds by result (ok / failed). failed indicates a Redis problem; accounting may be inaccurate",
		}, []string{"result"}),

		redisFallback: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "redis_fallback_total",
			Help:      "Fallbacks to local rate limiting/quota due to Redis being unavailable, by component (ratelimit / quota). Sustained growth indicates a Redis outage; tenant limits are only roughly enforced locally",
		}, []string{"component"}),

		usageDropped: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: namespace, Name: "usage_dropped_total",
			Help: "Usage records dropped because the usage queue was full (>0 means billing undercounts; should alert)",
		}),
		usageFailed: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: namespace, Name: "usage_write_failed_total",
			Help: "Usage records lost due to failed batch writes to PostgreSQL",
		}),
	}

	registry.MustRegister(
		m.requestsTotal,
		m.requestDuration,
		m.inflight,
		m.panics,
		m.authFailures,
		m.rateLimited,
		m.quotaRejected,
		m.quotaRefunds,
		m.redisFallback,
		m.usageDropped,
		m.usageFailed,
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)

	return m
}

// Handler returns the HTTP handler for /metrics (Prometheus text format).
func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{
		// On collection errors, continue serving the metrics that were gathered successfully
		ErrorHandling: promhttp.ContinueOnError,
	})
}

// ObserveRequest records the status code and duration of a request.
func (m *Metrics) ObserveRequest(method string, status int, seconds float64) {
	code := statusLabel(status)
	m.requestsTotal.WithLabelValues(method, code).Inc()
	m.requestDuration.WithLabelValues(method, code).Observe(seconds)
}

// IncInflight / DecInflight maintain the in-flight request gauge.
func (m *Metrics) IncInflight() { m.inflight.Inc() }
func (m *Metrics) DecInflight() { m.inflight.Dec() }

// IncPanic records a caught panic (Recovery also records a 500 status code).
func (m *Metrics) IncPanic() { m.panics.Inc() }

// IncAuthFailure records an authentication failure. reason has a bounded set of values (see the constants below).
func (m *Metrics) IncAuthFailure(reason string) {
	m.authFailures.WithLabelValues(reason).Inc()
}

// IncRateLimited records a rate-limit rejection.
func (m *Metrics) IncRateLimited(tenant string) {
	m.rateLimited.WithLabelValues(tenant).Inc()
}

// IncQuotaRejected records a quota rejection.
func (m *Metrics) IncQuotaRejected(tenant string) {
	m.quotaRejected.WithLabelValues(tenant).Inc()
}

// IncQuotaRefund records a quota refund (ok=false means the refund failed and should alert).
func (m *Metrics) IncQuotaRefund(ok bool) {
	result := "ok"
	if !ok {
		result = "failed"
	}
	m.quotaRefunds.WithLabelValues(result).Inc()
}

func (m *Metrics) IncUsageDropped()     { m.usageDropped.Inc() }
func (m *Metrics) AddUsageFailed(n int) { m.usageFailed.Add(float64(n)) }

// Authentication failure reasons (a bounded enum rather than using error messages as labels):
const (
	ReasonMissingToken     = "missing_token"
	ReasonInvalidKey       = "invalid_key"
	ReasonStoreUnavailable = "store_unavailable"
)

// statusLabel converts a status code to a label value.
// Exact codes are used instead of classes like "2xx": the set of codes in use is small,
// and exact values distinguish 400 from 404, which is more useful for troubleshooting.
func statusLabel(status int) string {
	if status <= 0 {
		// If the request was aborted (e.g. the client disconnected early), the status may
		// still be 0; normalize it to unknown to avoid a confusing "0" series
		return "unknown"
	}
	return strconv.Itoa(status)
}

// IncRedisFallback records a fallback to local enforcement because Redis was unavailable. component is bounded (ratelimit / quota).
func (m *Metrics) IncRedisFallback(component string) {
	m.redisFallback.WithLabelValues(component).Inc()
}
