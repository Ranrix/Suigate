package main

import (
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"gateway/internal/health"
)

func startTestServer(t *testing.T, d *health.Drainer, streamChunks int, chunkEvery time.Duration) (*http.Server, string) {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if d.Draining() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/stream", func(w http.ResponseWriter, r *http.Request) {
		for i := 0; i < streamChunks; i++ {
			_, _ = io.WriteString(w, "x")
			w.(http.Flusher).Flush()
			time.Sleep(chunkEvery)
		}
	})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: mux}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Close() })
	return srv, "http://" + ln.Addr().String()
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// Core scenario: in-flight streaming responses must complete during shutdown; while draining,
// /readyz returns 503 but the service remains available.
func TestGracefulShutdownLetsInflightStreamFinish(t *testing.T) {
	d := &health.Drainer{}
	srv, base := startTestServer(t, d, 6, 80*time.Millisecond) // stream lasts ~480ms
	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}

	streamDone := make(chan string, 1)
	go func() {
		resp, err := client.Get(base + "/stream")
		if err != nil {
			streamDone <- "ERR:" + err.Error()
			return
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		streamDone <- string(b)
	}()
	time.Sleep(100 * time.Millisecond) // ensure the stream has started

	shutdownErr := make(chan error, 1)
	go func() { shutdownErr <- gracefulShutdown(srv, d, 200*time.Millisecond, 3*time.Second, discardLogger()) }()
	time.Sleep(50 * time.Millisecond) // now in the drain phase

	resp, err := client.Get(base + "/readyz")
	if err != nil {
		t.Fatalf("service should still be reachable while draining: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("/readyz should return 503 after shutdown starts, got %d", resp.StatusCode)
	}

	if got := <-streamDone; got != "xxxxxx" {
		t.Errorf("in-flight stream must complete fully, want 6 bytes, got %q", got)
	}
	if err := <-shutdownErr; err != nil {
		t.Errorf("shutdown completed within grace period and should not return an error: %v", err)
	}
}

// Grace period exhausted with requests still running: force-close and return an error (the process must not hang).
func TestGracefulShutdownForcesCloseAfterGrace(t *testing.T) {
	d := &health.Drainer{}
	srv, base := startTestServer(t, d, 50, 100*time.Millisecond) // stream lasts ~5s, far beyond the grace period
	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}

	streamDone := make(chan string, 1)
	go func() {
		resp, err := client.Get(base + "/stream")
		if err != nil {
			streamDone <- ""
			return
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		streamDone <- string(b)
	}()
	time.Sleep(100 * time.Millisecond)

	start := time.Now()
	err := gracefulShutdown(srv, d, 10*time.Millisecond, 200*time.Millisecond, discardLogger())

	if err == nil {
		t.Fatal("requests did not finish within the grace period; an error should be returned")
	}
	if !strings.Contains(err.Error(), "forcibly") {
		t.Errorf("error message should indicate a forced close, got: %v", err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("should return shortly after the grace period, took %v", elapsed)
	}
	if got := <-streamDone; len(got) >= 50 {
		t.Errorf("stream should have been forcibly interrupted, received %d bytes", len(got))
	}
}
