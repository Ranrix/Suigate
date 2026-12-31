package proxy

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// deadlineRecorder is a ResponseWriter that supports write deadlines and records each one.
type deadlineRecorder struct {
	*httptest.ResponseRecorder
	deadlines []time.Time
}

func (r *deadlineRecorder) SetWriteDeadline(t time.Time) error {
	r.deadlines = append(r.deadlines, t)
	return nil
}

func TestDeadlineWriterExtendsDeadlineOnEveryWrite(t *testing.T) {
	rec := &deadlineRecorder{ResponseRecorder: httptest.NewRecorder()}
	w := NewDeadlineWriter(rec, 30*time.Second, 0)

	before := time.Now()
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("a"))
	time.Sleep(20 * time.Millisecond)
	_, _ = w.Write([]byte("b"))

	if len(rec.deadlines) != 3 {
		t.Fatalf("WriteHeader + 2 Writes should each extend the deadline once, got %d", len(rec.deadlines))
	}
	for i, dl := range rec.deadlines {
		if dl.Before(before.Add(30*time.Second)) || dl.After(time.Now().Add(30*time.Second)) {
			t.Errorf("deadline %d should be about now+30s, got %v", i, dl)
		}
	}
	if !rec.deadlines[2].After(rec.deadlines[0]) {
		t.Error("deadline should keep rolling forward while writing, not stay fixed")
	}
	if rec.Body.String() != "ab" {
		t.Errorf("data should be written unchanged, got %q", rec.Body.String())
	}
	if w.Unsupported() {
		t.Error("a writer supporting SetWriteDeadline should not be reported as unsupported")
	}
}

func TestDeadlineWriterNeverExceedsHardCap(t *testing.T) {
	rec := &deadlineRecorder{ResponseRecorder: httptest.NewRecorder()}
	start := time.Now()
	w := NewDeadlineWriter(rec, time.Hour, 50*time.Millisecond) // long rolling window, but only 50ms total cap

	_, _ = w.Write([]byte("x"))
	time.Sleep(10 * time.Millisecond)
	_, _ = w.Write([]byte("y"))

	hard := start.Add(50 * time.Millisecond)
	for i, dl := range rec.deadlines {
		if dl.After(hard.Add(5 * time.Millisecond)) {
			t.Errorf("deadline %d (%v) exceeds the total cap %v", i, dl, hard)
		}
	}
}

func TestDeadlineWriterHardCapAloneWithoutIdle(t *testing.T) {
	rec := &deadlineRecorder{ResponseRecorder: httptest.NewRecorder()}
	w := NewDeadlineWriter(rec, 0, time.Minute)
	_, _ = w.Write([]byte("x"))
	if len(rec.deadlines) != 1 {
		t.Errorf("a deadline should be set with only a total cap configured, got %d", len(rec.deadlines))
	}
}

// Underlying writer lacks write deadlines (e.g. httptest.ResponseRecorder): data is still
// written, protection is inactive, and this is detectable.
func TestDeadlineWriterDegradesGracefullyWhenUnsupported(t *testing.T) {
	rec := httptest.NewRecorder()
	w := NewDeadlineWriter(rec, time.Second, time.Minute)

	if _, err := w.Write([]byte("hello")); err != nil {
		t.Fatalf("write should not fail: %v", err)
	}
	if rec.Body.String() != "hello" {
		t.Errorf("data should be written unchanged, got %q", rec.Body.String())
	}
	if !w.Unsupported() {
		t.Error("should report inactive write-timeout protection so callers can alert")
	}
}

// The wrapper must keep Flush reachable: ReverseProxy finds it via http.ResponseController.
func TestDeadlineWriterKeepsFlushReachable(t *testing.T) {
	rec := httptest.NewRecorder()
	w := NewDeadlineWriter(rec, time.Second, 0)

	if err := http.NewResponseController(w).Flush(); err != nil {
		t.Fatalf("Flush should pass through the wrapper to the underlying writer: %v", err)
	}
	if !rec.Flushed {
		t.Error("underlying writer should receive Flush")
	}
}

// End to end: upstream stalls after the first chunk; the gateway should abort after the idle timeout instead of waiting.
func TestUpstreamBodyIdleTimeoutAbortsStalledStream(t *testing.T) {
	stalled := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "chunk-1\n")
		w.(http.Flusher).Flush()
		select { // simulate a hung backend: connection open but no more data
		case <-time.After(3 * time.Second):
		case <-r.Context().Done():
		}
	}))
	defer stalled.Close()

	pool := NewPool(WithBodyIdleTimeout(150 * time.Millisecond))
	rp, err := pool.Get(stalled.URL)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req := httptest.NewRequest(http.MethodPost, "/api/generate", strings.NewReader(`{}`)).WithContext(ctx)
	rec := httptest.NewRecorder()

	start := time.Now()
	rp.ServeHTTP(rec, req)
	elapsed := time.Since(start)

	if elapsed > 2*time.Second {
		t.Errorf("should abort after ~150ms idle, waited %v", elapsed)
	}
	if rec.Body.String() != "chunk-1\n" {
		t.Errorf("already received data should be forwarded unchanged, got %q", rec.Body.String())
	}
}

// A healthy stream (data keeps arriving) must not be cut by the idle timeout, even if
// its total duration far exceeds the idle window.
func TestUpstreamBodyIdleTimeoutDoesNotCutHealthyStream(t *testing.T) {
	healthy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for i := 0; i < 8; i++ { // ~400ms total, well over the 200ms idle window, but only 50ms between chunks
			_, _ = io.WriteString(w, "x")
			w.(http.Flusher).Flush()
			time.Sleep(50 * time.Millisecond)
		}
	}))
	defer healthy.Close()

	pool := NewPool(WithBodyIdleTimeout(200 * time.Millisecond))
	rp, _ := pool.Get(healthy.URL)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req := httptest.NewRequest(http.MethodPost, "/api/generate", strings.NewReader(`{}`)).WithContext(ctx)
	rec := httptest.NewRecorder()
	rp.ServeHTTP(rec, req)

	if rec.Body.String() != "xxxxxxxx" {
		t.Errorf("healthy stream should not be truncated, got %q", rec.Body.String())
	}
}
