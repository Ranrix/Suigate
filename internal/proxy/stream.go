package proxy

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"
)

// ---------------------------------------------------------------------------
// Part 1, client side: rolling write timeout (replaces http.Server.WriteTimeout)
// ---------------------------------------------------------------------------

// DeadlineWriter wraps http.ResponseWriter and pushes the write deadline forward before each write.
//
// Rationale: http.Server.WriteTimeout is an absolute deadline measured from when the
// request headers are read. At 300s, a 301-second conversation is cut off at 300s,
// after headers were already sent, so the client just sees an unexplained truncation.
// Setting WriteTimeout to 0 instead lets a slow client that stops reading pin a
// gateway goroutine and upstream connection indefinitely.
//
// The compromise is a rolling timeout: the deadline is extended as long as data keeps
// flowing; only a single write that fails to complete within idle (client stopped
// reading) is treated as stuck. maxTotal adds a hard cap per stream to prevent
// unbounded generation from holding the GPU.
//
// Relies on http.ResponseController: if the underlying writer does not support
// SetWriteDeadline (e.g. httptest.ResponseRecorder, or a wrapper lacking Unwrap),
// it silently degrades to no write timeout; callers can detect this via Unsupported().
type DeadlineWriter struct {
	http.ResponseWriter
	rc          *http.ResponseController
	idle        time.Duration
	hard        time.Time // zero means no total duration cap
	unsupported bool
}

// NewDeadlineWriter creates the wrapper. idle <= 0 disables the rolling timeout; maxTotal <= 0 disables the total cap.
func NewDeadlineWriter(w http.ResponseWriter, idle, maxTotal time.Duration) *DeadlineWriter {
	d := &DeadlineWriter{
		ResponseWriter: w,
		rc:             http.NewResponseController(w),
		idle:           idle,
	}
	if maxTotal > 0 {
		d.hard = time.Now().Add(maxTotal)
	}
	return d
}

// nextDeadline computes the deadline to set before this write; false means none is needed.
func (d *DeadlineWriter) nextDeadline() (time.Time, bool) {
	var dl time.Time
	if d.idle > 0 {
		dl = time.Now().Add(d.idle)
	}
	if !d.hard.IsZero() && (dl.IsZero() || dl.After(d.hard)) {
		dl = d.hard
	}
	return dl, !dl.IsZero()
}

func (d *DeadlineWriter) extend() {
	if d.unsupported {
		return
	}
	dl, ok := d.nextDeadline()
	if !ok {
		return
	}
	if err := d.rc.SetWriteDeadline(dl); err != nil && errors.Is(err, http.ErrNotSupported) {
		d.unsupported = true
	}
}

func (d *DeadlineWriter) WriteHeader(code int) {
	d.extend()
	d.ResponseWriter.WriteHeader(code)
}

func (d *DeadlineWriter) Write(p []byte) (int, error) {
	d.extend()
	return d.ResponseWriter.Write(p)
}

// Unwrap lets http.ResponseController reach Flush / Hijack through this wrapper.
// ReverseProxy flushes this way; without it streaming would break.
func (d *DeadlineWriter) Unwrap() http.ResponseWriter { return d.ResponseWriter }

// Unsupported reports whether the underlying writer lacks write deadline support (protection inactive).
func (d *DeadlineWriter) Unsupported() bool { return d.unsupported }

// ---------------------------------------------------------------------------
// Part 2, upstream side: response body idle timeout
// ---------------------------------------------------------------------------

// idleCancelKey carries the upstream request cancel func from Rewrite to ModifyResponse.
type idleCancelKey struct{}

// idleTimeoutBody wraps the upstream response body and cancels the request if the
// upstream produces no bytes within d.
//
// Rationale: when a model backend hangs (stuck GPU, frozen process) the TCP connection
// stays open, so the gateway would wait forever, holding the client connection, a
// goroutine and the tenant's concurrency slot. ResponseHeaderTimeout only covers
// headers, not a stream that stalls midway.
//
// The timer only covers time spent waiting for upstream data: it starts before each
// Read and stops when Read returns. Time the gateway spends not reading because the
// client is slow does not count as upstream idleness.
type idleTimeoutBody struct {
	io.ReadCloser
	timer  *time.Timer
	d      time.Duration
	cancel context.CancelFunc
}

func newIdleTimeoutBody(rc io.ReadCloser, d time.Duration, cancel context.CancelFunc, onIdle func()) io.ReadCloser {
	b := &idleTimeoutBody{ReadCloser: rc, d: d, cancel: cancel}
	b.timer = time.AfterFunc(d, func() {
		if onIdle != nil {
			onIdle()
		}
		cancel()
	})
	b.timer.Stop() // stopped initially; only runs during Read
	return b
}

func (b *idleTimeoutBody) Read(p []byte) (int, error) {
	b.timer.Reset(b.d)
	n, err := b.ReadCloser.Read(p)
	b.timer.Stop()
	return n, err
}

func (b *idleTimeoutBody) Close() error {
	b.timer.Stop()
	err := b.ReadCloser.Close()
	b.cancel() // release the context derived for this request
	return err
}
