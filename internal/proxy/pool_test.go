package proxy

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// recordingTransport records the request the upstream actually receives and can return an error on demand.
type recordingTransport struct {
	err  error
	last *http.Request
}

func (r *recordingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	r.last = req
	if r.err != nil {
		return nil, r.err
	}
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(`{"response":"ok"}`)),
		Request:    req,
	}, nil
}

// serve runs a request through the ReverseProxy. The request carries a cancelable
// context because real server requests always have a Done channel.
func serve(t *testing.T, pool *Pool, backend string, mutate func(*http.Request)) *httptest.ResponseRecorder {
	t.Helper()
	rp, err := pool.Get(backend)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req := httptest.NewRequest(http.MethodPost, "/api/generate", strings.NewReader(`{"model":"m"}`)).WithContext(ctx)
	if mutate != nil {
		mutate(req)
	}
	rec := httptest.NewRecorder()
	rp.ServeHTTP(rec, req)
	return rec
}

func TestClientCredentialsAreNotForwarded(t *testing.T) {
	rt := &recordingTransport{}
	pool := NewPool(WithTransport(rt))

	serve(t, pool, "http://upstream.invalid:11434", func(r *http.Request) {
		r.Header.Set("Authorization", "Bearer tenant-secret-key")
		r.Header.Set("Proxy-Authorization", "Basic abc")
		r.Header.Set("Cookie", "session=abc")
		r.Header.Set("X-Api-Key", "tenant-secret-key")
		r.Header.Set("X-Request-ID", "trace-1")
		r.Header.Set("X-Forwarded-For", "6.6.6.6") // client-spoofed source IP
	})

	if rt.last == nil {
		t.Fatal("request did not reach upstream")
	}
	for _, h := range clientCredentialHeaders {
		if v := rt.last.Header.Get(h); v != "" {
			t.Errorf("%s should not be forwarded upstream, got %q", h, v)
		}
	}
	if got := rt.last.Header.Get("X-Request-ID"); got != "trace-1" {
		t.Errorf("X-Request-ID should be forwarded upstream for log correlation, got %q", got)
	}
	if xff := rt.last.Header.Get("X-Forwarded-For"); strings.Contains(xff, "6.6.6.6") {
		t.Errorf("client-spoofed X-Forwarded-For should not reach upstream, got %q", xff)
	}
	if rt.last.URL.Host != "upstream.invalid:11434" {
		t.Errorf("should forward to the target backend, got %q", rt.last.URL.Host)
	}
}

func TestGatewayUsesItsOwnUpstreamCredential(t *testing.T) {
	rt := &recordingTransport{}
	pool := NewPool(
		WithTransport(rt),
		WithUpstreamAuthorization(func(backend string) string {
			if backend == "http://secured.invalid" {
				return "Bearer gateway-upstream-token"
			}
			return ""
		}),
	)

	serve(t, pool, "http://secured.invalid", func(r *http.Request) {
		r.Header.Set("Authorization", "Bearer tenant-secret-key")
	})
	if got := rt.last.Header.Get("Authorization"); got != "Bearer gateway-upstream-token" {
		t.Errorf("upstream should receive the gateway's own credential, got %q", got)
	}

	serve(t, pool, "http://open.invalid", func(r *http.Request) {
		r.Header.Set("Authorization", "Bearer tenant-secret-key")
	})
	if got := rt.last.Header.Get("Authorization"); got != "" {
		t.Errorf("backend without a configured credential should receive no Authorization, got %q", got)
	}
}

type timeoutError struct{}

func (timeoutError) Error() string   { return "i/o timeout" }
func (timeoutError) Timeout() bool   { return true }
func (timeoutError) Temporary() bool { return false }

func TestUpstreamErrorsAreClassifiedAndRedacted(t *testing.T) {
	const internal = "dial tcp 10.1.2.3:11434: connect: connection refused"

	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantMsg    string
	}{
		{"connection refused", errors.New(internal), http.StatusBadGateway, "upstream backend unavailable"},
		{"client canceled", context.Canceled, 499, "client closed request"},
		{"wrapped cancel", errors.Join(errors.New("round trip"), context.Canceled), 499, "client closed request"},
		{"context deadline", context.DeadlineExceeded, http.StatusGatewayTimeout, "upstream backend timeout"},
		{"network timeout", timeoutError{}, http.StatusGatewayTimeout, "upstream backend timeout"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pool := NewPool(WithTransport(&recordingTransport{err: tc.err}))
			rec := serve(t, pool, "http://10.1.2.3:11434", nil)

			if rec.Code != tc.wantStatus {
				t.Errorf("expected status %d, got %d", tc.wantStatus, rec.Code)
			}
			body := rec.Body.String()
			if !strings.Contains(body, tc.wantMsg) {
				t.Errorf("response body should contain %q, got %s", tc.wantMsg, body)
			}
			// internal addresses and raw errors must never be returned to the caller
			for _, leaked := range []string{"10.1.2.3", "dial tcp", "connection refused", "i/o timeout"} {
				if strings.Contains(body, leaked) {
					t.Errorf("response body leaked internal detail %q: %s", leaked, body)
				}
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Errorf("expected Content-Type application/json, got %q", ct)
			}
		})
	}
}

func TestGetRejectsMalformedBackend(t *testing.T) {
	pool := NewPool()
	for _, backend := range []string{
		"localhost:11434", // missing scheme
		"http://",         // no host
		"ftp://host:21",   // unsupported scheme
		"://bad",          // not a URL at all
		"",
	} {
		if _, err := pool.Get(backend); err == nil {
			t.Errorf("backend address %q should be rejected", backend)
		}
	}
	if _, err := pool.Get("https://vllm.internal:8000"); err != nil {
		t.Errorf("valid address should not error: %v", err)
	}
}

func TestGetCachesProxyPerBackend(t *testing.T) {
	pool := NewPool()
	a1, _ := pool.Get("http://a.invalid")
	a2, _ := pool.Get("http://a.invalid")
	b, _ := pool.Get("http://b.invalid")
	if a1 != a2 {
		t.Error("the same backend should reuse the same ReverseProxy")
	}
	if a1 == b {
		t.Error("different backends should not share an instance")
	}
}
