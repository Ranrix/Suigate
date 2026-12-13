package proxy

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNewTransportDefaultsAndSafetyFlags(t *testing.T) {
	tr := NewTransport(TransportConfig{})

	if tr.MaxIdleConnsPerHost != 64 {
		t.Errorf("MaxIdleConnsPerHost should default to 64 (net/http default of 2 causes frequent reconnects), got %d", tr.MaxIdleConnsPerHost)
	}
	if !tr.DisableCompression {
		t.Error("gateway must pass bodies through unchanged; Transport must not add gzip and decompress")
	}
	if tr.Proxy != nil {
		t.Error("connections to internal backends must not be affected by HTTP_PROXY")
	}
	if tr.ResponseHeaderTimeout != 300*time.Second || tr.IdleConnTimeout != 90*time.Second {
		t.Errorf("unexpected default timeouts: header=%v idle=%v", tr.ResponseHeaderTimeout, tr.IdleConnTimeout)
	}
}

func TestNewTransportHonoursOverrides(t *testing.T) {
	tr := NewTransport(TransportConfig{
		ResponseHeaderTimeout: 5 * time.Second,
		MaxIdleConnsPerHost:   7,
		MaxConnsPerHost:       3,
	})
	if tr.ResponseHeaderTimeout != 5*time.Second || tr.MaxIdleConnsPerHost != 7 || tr.MaxConnsPerHost != 3 {
		t.Errorf("explicit config should take effect: %+v", tr)
	}
}

// Upstream never sends response headers: the request should time out and be
// classified as 504 (not 502, and not hang).
func TestResponseHeaderTimeoutSurfacesAs504(t *testing.T) {
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(500 * time.Millisecond):
		case <-r.Context().Done():
		}
	}))
	defer slow.Close()

	pool := NewPool(WithTransport(NewTransport(TransportConfig{ResponseHeaderTimeout: 100 * time.Millisecond})))
	rp, err := pool.Get(slow.URL)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req := httptest.NewRequest(http.MethodPost, "/api/generate", strings.NewReader(`{}`)).WithContext(ctx)
	rec := httptest.NewRecorder()

	start := time.Now()
	rp.ServeHTTP(rec, req)

	if rec.Code != http.StatusGatewayTimeout {
		t.Errorf("expected 504, got %d (body=%s)", rec.Code, rec.Body.String())
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("should return shortly after the header timeout, took %v", elapsed)
	}
}

// Backend unreachable: fail fast with 502 instead of waiting for the OS TCP timeout.
func TestDialFailureSurfacesAs502(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	addr := srv.URL
	srv.Close() // closed: nothing listens on the port

	pool := NewPool(WithTransport(NewTransport(TransportConfig{DialTimeout: 500 * time.Millisecond})))
	rp, _ := pool.Get(addr)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req := httptest.NewRequest(http.MethodPost, "/api/generate", strings.NewReader(`{}`)).WithContext(ctx)
	rec := httptest.NewRecorder()
	rp.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Errorf("connection refused should yield 502, got %d", rec.Code)
	}
}
