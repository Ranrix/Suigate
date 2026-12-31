package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gateway/internal/auth"
	"gateway/internal/config"
	"gateway/internal/health"
	"gateway/internal/metrics"
	"gateway/internal/middleware"
	"gateway/internal/proxy"
	"gateway/internal/ratelimit"
	"gateway/internal/router"

	"github.com/gin-gonic/gin"
)

// ---------- Fakes: make ordering and billing semantics directly assertable without real Redis/PG ----------

type fakeTenantStore struct {
	tenant *auth.Tenant
	err    error
}

func (f *fakeTenantStore) Lookup(ctx context.Context, apiKey string) (*auth.Tenant, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.tenant == nil || apiKey != "test-key" {
		return nil, auth.ErrTenantNotFound
	}
	return f.tenant, nil
}

type fakeLimiter struct {
	allowed bool
	err     error
	calls   int
}

func (f *fakeLimiter) Allow(ctx context.Context, tenantID string, rps float64, burst int) (bool, error) {
	f.calls++
	return f.allowed, f.err
}

type fakeQuota struct {
	allowed                   bool
	err                       error
	consumeCalls, refundCalls int
	consumed, refunded        []ratelimit.Reservation
}

func (f *fakeQuota) Consume(ctx context.Context, tenantID string, dailyCap int) (ratelimit.Reservation, bool, error) {
	f.consumeCalls++
	res := ratelimit.Reservation{Key: fmt.Sprintf("fake-quota-%d", f.consumeCalls)}
	f.consumed = append(f.consumed, res)
	return res, f.allowed, f.err
}

func (f *fakeQuota) Refund(ctx context.Context, res ratelimit.Reservation) (int64, error) {
	f.refundCalls++
	f.refunded = append(f.refunded, res)
	return 0, nil
}

type fakeProber struct {
	results []health.Result
	healthy bool
}

func (f *fakeProber) Run(ctx context.Context) ([]health.Result, bool) {
	return f.results, f.healthy
}

// stubTransport is a fake RoundTripper that dictates the upstream result without any real network.
// This keeps tests fast and independent of the environment (no network or port conflicts).
type stubTransport struct {
	status int
	body   string
	err    error
}

func (s *stubTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if s.err != nil {
		return nil, s.err
	}
	if s.status == 0 {
		s.status = http.StatusOK
	}
	return &http.Response{
		StatusCode: s.status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(s.body)),
		Request:    req,
	}, nil
}

// upstreamOK simulates a healthy upstream model service.
func upstreamOK() *proxy.Pool {
	return proxy.NewPool(proxy.WithTransport(&stubTransport{body: `{"response":"ok"}`}))
}

// upstreamDown simulates an unreachable upstream model service (Ollama/vLLM down).
func upstreamDown() *proxy.Pool {
	return proxy.NewPool(proxy.WithTransport(&stubTransport{err: errors.New("connection refused")}))
}

// upstreamStatus simulates an upstream returning a non-2xx status (e.g. 404 for an unknown model).
func upstreamStatus(status int, body string) *proxy.Pool {
	return proxy.NewPool(proxy.WithTransport(&stubTransport{status: status, body: body}))
}

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	// Log output is not needed in tests (log formatting is covered by internal/logger tests).
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	m.Run()
}

// testEnv exposes all observable components of a test run for assertions.
type testEnv struct {
	engine  *gin.Engine
	limiter *fakeLimiter
	quota   *fakeQuota
	metrics *metrics.Metrics
	prober  *fakeProber
}

func newTestEnv(t *testing.T, pool *proxy.Pool) *testEnv {
	t.Helper()

	env := &testEnv{
		limiter: &fakeLimiter{allowed: true},
		quota:   &fakeQuota{allowed: true},
		metrics: metrics.New(),
		prober: &fakeProber{
			results: []health.Result{{Name: "redis", OK: true}, {Name: "postgres", OK: true}},
			healthy: true,
		},
	}

	modelRouter := router.NewRouter()
	modelRouter.Register("qwen2.5", "http://upstream.invalid")

	env.engine = buildEngine(engineDeps{
		tenantStore: &fakeTenantStore{tenant: &auth.Tenant{
			ID: "tenant-a", Name: "Test Tenant", RPS: 10, Burst: 10, DailyCap: 100,
		}},
		rateLimiter:  env.limiter,
		quotaTracker: env.quota,
		modelRouter:  modelRouter,
		proxyPool:    pool,
		metrics:      env.metrics,
		prober:       env.prober,
		maxBodyBytes: 10 << 20,
	})
	return env
}

func doRequest(engine *gin.Engine, body string, withAuth bool) *httptest.ResponseRecorder {
	// The request must carry a cancellable context.
	// Requests built by httptest.NewRequest have a nil Context().Done(), and when
	// ReverseProxy sees a nil Done it falls back to the deprecated http.CloseNotifier
	// interface, which gin's ResponseWriter does not implement (it panics).
	// Real server request contexts always have a Done channel, so simulate that here;
	// otherwise the test would not exercise the production code path.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodPost, "/api/generate", strings.NewReader(body)).WithContext(ctx)
	req.Header.Set("Content-Type", "application/json")
	if withAuth {
		req.Header.Set("Authorization", "Bearer test-key")
	}
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

// scrapeMetrics fetches the /metrics text once to assert that metrics were recorded.
func scrapeMetrics(t *testing.T, engine *gin.Engine) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("/metrics: want 200, got %d", rec.Code)
	}
	return rec.Body.String()
}

// ---------- Auth: fail-closed ----------

func TestAuthRejectsMissingKey(t *testing.T) {
	env := newTestEnv(t, upstreamDown())

	rec := doRequest(env.engine, `{"model":"qwen2.5","prompt":"hi"}`, false)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("want 401, got %d", rec.Code)
	}
	// A request that fails auth must never reach rate limiting/quota; otherwise unauthenticated traffic could consume quota.
	if env.limiter.calls != 0 || env.quota.consumeCalls != 0 {
		t.Errorf("processing should stop after auth failure, rate limiter calls=%d quota calls=%d", env.limiter.calls, env.quota.consumeCalls)
	}
	if !strings.Contains(scrapeMetrics(t, env.engine), `gateway_auth_failures_total{reason="missing_token"} 1`) {
		t.Error("auth failures should be recorded in metrics")
	}
}

func TestAuthFailsClosedWhenStoreUnavailable(t *testing.T) {
	env := newTestEnv(t, upstreamDown())
	env.engine = buildEngine(engineDeps{
		// Simulate a database outage: not "not found" but "cannot look up".
		tenantStore:  &fakeTenantStore{err: errors.New("database connection failed")},
		rateLimiter:  env.limiter,
		quotaTracker: env.quota,
		modelRouter:  router.NewRouter(),
		proxyPool:    upstreamDown(),
		metrics:      env.metrics,
		prober:       env.prober,
		maxBodyBytes: 10 << 20,
	})

	rec := doRequest(env.engine, `{"model":"qwen2.5","prompt":"hi"}`, true)

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("want 503 (fail-closed) when auth store is unavailable, got %d", rec.Code)
	}
}

// ---------- Ordering and billing semantics ----------

func TestUnknownModelDoesNotConsumeQuota(t *testing.T) {
	env := newTestEnv(t, upstreamDown())

	rec := doRequest(env.engine, `{"model":"not-exist","prompt":"hi"}`, true)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rec.Code)
	}
	// Core assertion: a request that never reaches a backend must not consume the tenant's daily quota.
	if env.quota.consumeCalls != 0 {
		t.Errorf("unknown model should not consume quota, consumed %d times", env.quota.consumeCalls)
	}
	// Rate limiting still counts: it protects gateway capacity, which any arriving request uses.
	if env.limiter.calls != 1 {
		t.Errorf("rate limiter should count per request (1), got %d", env.limiter.calls)
	}
}

func TestUpstreamFailureRefundsQuota(t *testing.T) {
	env := newTestEnv(t, upstreamDown())

	rec := doRequest(env.engine, `{"model":"qwen2.5","prompt":"hi"}`, true)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("want 502, got %d", rec.Code)
	}
	if env.quota.consumeCalls != 1 {
		t.Errorf("quota should be reserved once (prevents over-issuance under concurrency), got %d", env.quota.consumeCalls)
	}
	// The tenant received nothing (502), so the quota must be refunded.
	if env.quota.refundCalls != 1 {
		t.Errorf("upstream 502 should refund quota, refunds=%d", env.quota.refundCalls)
	}
	if !strings.Contains(scrapeMetrics(t, env.engine), `gateway_quota_refunds_total{result="ok"} 1`) {
		t.Error("refunds should be recorded in metrics")
	}
}

// Upstream 4xx: the caller sent bad parameters (e.g. the backend lacks the model);
// the request was actually processed and answered, so it is billed and not refunded.
func TestUpstream4xxIsStillBilled(t *testing.T) {
	env := newTestEnv(t, upstreamStatus(http.StatusNotFound, `{"error":"model not found"}`))

	rec := doRequest(env.engine, `{"model":"qwen2.5","prompt":"hi"}`, true)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("want 404 (upstream status passed through), got %d", rec.Code)
	}
	if env.quota.consumeCalls != 1 || env.quota.refundCalls != 0 {
		t.Errorf("upstream 4xx should be billed, got consumed=%d refunded=%d", env.quota.consumeCalls, env.quota.refundCalls)
	}
}

func TestSuccessConsumesQuotaWithoutRefund(t *testing.T) {
	env := newTestEnv(t, upstreamOK())

	rec := doRequest(env.engine, `{"model":"qwen2.5","prompt":"hi"}`, true)

	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}
	if env.quota.consumeCalls != 1 || env.quota.refundCalls != 0 {
		t.Errorf("successful request should be billed without refund, got consumed=%d refunded=%d", env.quota.consumeCalls, env.quota.refundCalls)
	}
}

func TestQuotaExceededReturns429(t *testing.T) {
	env := newTestEnv(t, upstreamDown())
	env.quota.allowed = false

	rec := doRequest(env.engine, `{"model":"qwen2.5","prompt":"hi"}`, true)

	if rec.Code != http.StatusTooManyRequests {
		t.Errorf("want 429, got %d", rec.Code)
	}
	// A request rejected by quota was neither charged nor forwarded, so there is nothing to refund.
	if env.quota.consumeCalls != 1 || env.quota.refundCalls != 0 {
		t.Errorf("want consumed=1 refunded=0, got consumed=%d refunded=%d", env.quota.consumeCalls, env.quota.refundCalls)
	}
	if !strings.Contains(scrapeMetrics(t, env.engine), `gateway_quota_rejected_total{tenant="tenant-a"} 1`) {
		t.Error("quota rejections should be recorded in metrics")
	}
}

func TestQuotaFailOpenWhenRedisDown(t *testing.T) {
	env := newTestEnv(t, upstreamDown())
	env.quota.err = errors.New("redis connection failed")

	rec := doRequest(env.engine, `{"model":"qwen2.5","prompt":"hi"}`, true)

	// fail-open: when the quota system fails, requests pass and the upstream decides the result (502 here).
	if rec.Code != http.StatusBadGateway {
		t.Errorf("quota failure should degrade to allow (final 502), got %d", rec.Code)
	}
	if env.quota.refundCalls != 0 {
		t.Errorf("nothing was charged so nothing should be refunded, refunds=%d", env.quota.refundCalls)
	}
}

func TestRateLimitRejectionIsCounted(t *testing.T) {
	env := newTestEnv(t, upstreamOK())
	env.limiter.allowed = false

	rec := doRequest(env.engine, `{"model":"qwen2.5","prompt":"hi"}`, true)

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("want 429, got %d", rec.Code)
	}
	// A rate-limited request must not reach quota (let alone be forwarded).
	if env.quota.consumeCalls != 0 {
		t.Errorf("rate-limited request should not consume quota, got %d", env.quota.consumeCalls)
	}
	if !strings.Contains(scrapeMetrics(t, env.engine), `gateway_rate_limited_total{tenant="tenant-a"} 1`) {
		t.Error("rate limit rejections should be recorded in metrics")
	}
}

// Access logs must be structured with status / latency_ms / tenant / request_id fields
// so the log platform can search and aggregate by tenant and request ID.
func TestAccessLogIsStructured(t *testing.T) {
	var buf bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previous) })

	env := newTestEnv(t, upstreamOK())
	doRequest(env.engine, `{"model":"qwen2.5","prompt":"hi"}`, true)

	line := buf.String()
	for _, want := range []string{
		`"msg":"request"`, `"status":200`, `"tenant":"tenant-a"`,
		`"request_id":`, `"latency_ms":`, `"path":"/api/generate"`,
	} {
		if !strings.Contains(line, want) {
			t.Errorf("access log missing field %s, got:\n%s", want, line)
		}
	}
}

// ---------- Probes ----------

func TestReadyzReportsUnhealthyDependency(t *testing.T) {
	env := newTestEnv(t, upstreamOK())
	env.prober.healthy = false
	env.prober.results = []health.Result{{Name: "redis", OK: true}, {Name: "postgres", OK: false, Error: "connection refused"}}

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()
	env.engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("/readyz: want 503 when a dependency is down, got %d", rec.Code)
	}
	// The failure must show which check failed (needed for troubleshooting).
	if !strings.Contains(rec.Body.String(), "postgres") || !strings.Contains(rec.Body.String(), "connection refused") {
		t.Errorf("response should include the failed check and reason, got: %s", rec.Body.String())
	}
}

func TestHealthzStaysOKWhenDependencyIsDown(t *testing.T) {
	env := newTestEnv(t, upstreamOK())
	env.prober.healthy = false

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	env.engine.ServeHTTP(rec, req)

	// Liveness ignores dependencies: otherwise a Redis blip would make K8s restart all replicas,
	// turning a dependency failure into a self-inflicted full outage.
	if rec.Code != http.StatusOK {
		t.Errorf("liveness probe should not depend on dependencies, want 200, got %d", rec.Code)
	}
}

// ---------- Metrics and tracing ----------

func TestMetricsEndpointExposesExpectedSeries(t *testing.T) {
	env := newTestEnv(t, upstreamOK())
	doRequest(env.engine, `{"model":"qwen2.5","prompt":"hi"}`, true)

	body := scrapeMetrics(t, env.engine)

	for _, want := range []string{
		`gateway_requests_total{method="POST",status="200"} 1`,
		"gateway_request_duration_seconds_bucket", // histogram buckets
		"gateway_inflight_requests 0",             // should return to 0 after the request
		"gateway_panics_total 0",
		"go_goroutines", // Go runtime metrics (for leak diagnosis)
	} {
		if !strings.Contains(body, want) {
			t.Errorf("/metrics output missing %q", want)
		}
	}
}

func TestInflightReturnsToZeroAfterRequest(t *testing.T) {
	env := newTestEnv(t, upstreamDown())
	doRequest(env.engine, `{"model":"qwen2.5","prompt":"hi"}`, true)

	if !strings.Contains(scrapeMetrics(t, env.engine), "gateway_inflight_requests 0") {
		t.Error("inflight must return to 0 after the request (otherwise the gauge only grows and hides real concurrency)")
	}
}

func TestRequestIDIsPropagatedAndSanitised(t *testing.T) {
	env := newTestEnv(t, upstreamOK())

	// A valid caller-supplied request id must be passed through unchanged so upstream and downstream can be correlated.
	req := httptest.NewRequest(http.MethodPost, "/api/generate", strings.NewReader(`{"model":"qwen2.5","prompt":"hi"}`))
	req.Header.Set("Authorization", "Bearer test-key")
	req.Header.Set("X-Request-ID", "trace-abc-123")
	rec := httptest.NewRecorder()
	env.engine.ServeHTTP(rec, req)
	if got := rec.Header().Get("X-Request-ID"); got != "trace-abc-123" {
		t.Errorf("valid request id should be passed through, got %q", got)
	}

	// An invalid value containing a newline (log injection) must be discarded and regenerated.
	req2 := httptest.NewRequest(http.MethodPost, "/api/generate", strings.NewReader(`{"model":"qwen2.5","prompt":"hi"}`))
	req2.Header.Set("Authorization", "Bearer test-key")
	req2.Header.Set("X-Request-ID", "evil\ninjected")
	rec2 := httptest.NewRecorder()
	env.engine.ServeHTTP(rec2, req2)
	if got := rec2.Header().Get("X-Request-ID"); got == "evil\ninjected" || got == "" {
		t.Errorf("invalid request id should be replaced with a newly generated value, got %q", got)
	}
}

func TestPanicIsRecoveredAndCounted(t *testing.T) {
	m := metrics.New()
	r := gin.New()
	// Middleware order matches engine.go.
	r.Use(
		middleware.RequestIDMiddleware(),
		middleware.RecoveryMiddleware(m),
		middleware.MetricsMiddleware(m),
		middleware.LoggingMiddleware(),
	)
	r.GET("/boom", func(c *gin.Context) { panic("boom") })
	r.GET(middleware.MetricsPath, gin.WrapH(m.Handler()))

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/boom", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("panic should be recovered as 500, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "internal server error") {
		t.Errorf("panic response body should use the standard JSON shape, got: %s", rec.Body.String())
	}

	metricsRec := httptest.NewRecorder()
	r.ServeHTTP(metricsRec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if !strings.Contains(metricsRec.Body.String(), "gateway_panics_total 1") {
		t.Error("panics should be recorded in metrics (a panic skips the Metrics middleware epilogue, so Recovery records it)")
	}
}

// ---------- Config file smoke test ----------

// TestShippedConfigLoads ensures the repository's config/config.yaml loads:
// strict field validation and ${VAR} interpolation both pass. Discovering a broken
// config at deploy time is far more costly than catching it in tests.
func TestShippedConfigLoads(t *testing.T) {
	cfg, err := config.Load("config/config.yaml")
	if err != nil {
		t.Fatalf("failed to load the repository's config/config.yaml: %v", err)
	}
	if cfg.Server.Port == 0 || cfg.Redis.Addr == "" || len(cfg.Models) == 0 {
		t.Errorf("parsed config is incomplete: %+v", cfg)
	}
}
