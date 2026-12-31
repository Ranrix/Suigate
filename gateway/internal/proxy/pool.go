// Package proxy forwards requests to downstream model services (Ollama, vLLM, etc.),
// with streaming support and multiple backends.
package proxy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"time"

	"gateway/internal/logger"
)

// Pool caches ReverseProxy instances per backend address to avoid creating one per request.
// httputil.ReverseProxy is safe for concurrent use, so reusing it saves repeated
// URL parsing and setup overhead.
type Pool struct {
	mu           sync.Mutex
	proxies      map[string]*httputil.ReverseProxy
	transport    http.RoundTripper
	upstreamAuth func(backend string) string
	bodyIdle     time.Duration
}

type requestAuthorizationKey struct{}

// WithRequestAuthorization sets a per-request upstream credential for a proxy
// call. It is applied after tenant credentials have been stripped.
func WithRequestAuthorization(ctx context.Context, value string) context.Context {
	return context.WithValue(ctx, requestAuthorizationKey{}, value)
}

// Option tweaks Pool behavior at construction time.
// Variadic options keep the common case as a zero-config proxy.NewPool() call.
type Option func(*Pool)

// WithTransport replaces the underlying HTTP transport.
//
// Two uses:
//  1. In production, tune the upstream connection pool and handshake/header
//     timeouts (http.DefaultTransport's reuse settings are not always suited to
//     long-lived streaming, so a custom transport can be injected here);
//  2. In unit tests, inject a fake RoundTripper to simulate "downstream returns
//     200" and "downstream unreachable" without a real listener.
func WithTransport(rt http.RoundTripper) Option {
	return func(p *Pool) { p.transport = rt }
}

// WithUpstreamAuthorization makes the gateway use its own credential for a backend.
// fn receives the backend address and returns the full Authorization header value
// (e.g. "Bearer sk-xxx"); an empty string means the backend needs no credential.
//
// This complements stripping tenant credentials below: tenant keys never reach
// the upstream, which (e.g. vLLM with --api-key) trusts the gateway's credential.
func WithUpstreamAuthorization(fn func(backend string) string) Option {
	return func(p *Pool) { p.upstreamAuth = fn }
}

// WithBodyIdleTimeout sets the upstream response body idle timeout: if a streaming
// upstream produces no data for this long, the request is aborted (see idleTimeoutBody
// in stream.go). <= 0 disables it. It should exceed the model's longest pause after
// the first token, typically 30-120 seconds.
func WithBodyIdleTimeout(d time.Duration) Option {
	return func(p *Pool) { p.bodyIdle = d }
}

func NewPool(opts ...Option) *Pool {
	p := &Pool{
		proxies:   make(map[string]*httputil.ReverseProxy),
		transport: http.DefaultTransport,
	}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

// clientCredentialHeaders are credential headers that must not be forwarded from the client to the upstream.
var clientCredentialHeaders = []string{
	"Authorization",       // tenant API key: forwarding it would leak it into upstream access logs
	"Proxy-Authorization", // same reason
	"Cookie",              // no session semantics between gateway and upstream; forwarding only leaks
	"X-Api-Key",           // another common way to pass API keys
}

// Get returns (or creates) the ReverseProxy for a backend address.
func (p *Pool) Get(backend string) (*httputil.ReverseProxy, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if rp, ok := p.proxies[backend]; ok {
		return rp, nil
	}

	target, err := url.Parse(backend)
	if err != nil {
		return nil, fmt.Errorf("invalid backend url %q: %w", backend, err)
	}
	// url.Parse accepts addresses without scheme/host (e.g. missing http://),
	// which would produce confusing forwarding results, so reject them here.
	if (target.Scheme != "http" && target.Scheme != "https") || target.Host == "" {
		return nil, fmt.Errorf("invalid backend url %q: expected http(s)://host:port", backend)
	}

	var upstreamAuth string
	if p.upstreamAuth != nil {
		upstreamAuth = p.upstreamAuth(backend)
	}
	bodyIdle := p.bodyIdle

	rp := &httputil.ReverseProxy{
		Transport: p.transport,

		// Streaming: a negative FlushInterval flushes to the client immediately on
		// every write instead of waiting for the buffer to fill. This is what lets
		// SSE / NDJSON streaming responses arrive in real time.
		FlushInterval: -1 * time.Nanosecond,

		// Use Rewrite rather than NewSingleHostReverseProxy's Director:
		//   - Rewrite strips inbound Forwarded / X-Forwarded-* headers before it runs,
		//     so clients cannot spoof their source IP to the upstream;
		//   - SetURL sets the outbound Host to the backend's Host (Director keeps the
		//     client's Host, which breaks upstream virtual hosting or cert checks).
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(target)
			pr.SetXForwarded()

			for _, h := range clientCredentialHeaders {
				pr.Out.Header.Del(h)
			}
			// Do not forward the browser's compression preferences to the model
			// backend. DisableCompression prevents the transport from negotiating
			// compression on its own, but an explicit inbound Accept-Encoding is
			// still forwarded. Compressed SSE cannot be inspected by UsageMiddleware.
			pr.Out.Header.Del("Accept-Encoding")
			authorization := upstreamAuth
			if requestAuthorization, ok := pr.Out.Context().Value(requestAuthorizationKey{}).(string); ok {
				authorization = requestAuthorization
			}
			if authorization != "" {
				pr.Out.Header.Set("Authorization", authorization)
			}

			// Prepare a cancelable context for the upstream body idle timeout; the cancel
			// func is stored in the context and retrieved in ModifyResponse.
			if bodyIdle > 0 {
				ctx, cancel := context.WithCancel(pr.Out.Context())
				pr.Out = pr.Out.WithContext(context.WithValue(ctx, idleCancelKey{}, cancel))
			}

			// Preserve previous behavior: don't invent a User-Agent if the client sent none
			// (otherwise Go's transport adds "Go-http-client/x.y").
			if _, ok := pr.Out.Header["User-Agent"]; !ok {
				pr.Out.Header.Set("User-Agent", "")
			}
		},

		ModifyResponse: func(resp *http.Response) error {
			if bodyIdle <= 0 || resp.Request == nil || resp.StatusCode == http.StatusSwitchingProtocols {
				return nil
			}
			cancel, ok := resp.Request.Context().Value(idleCancelKey{}).(context.CancelFunc)
			if !ok {
				return nil
			}
			reqCtx := resp.Request.Context()
			resp.Body = newIdleTimeoutBody(resp.Body, bodyIdle, cancel, func() {
				logger.FromContext(reqCtx).Warn("upstream stream idle for too long, aborted",
					"backend", backend, "idle", bodyIdle.String())
			})
			return nil
		},

		// Backend error handling. Error details go to logs only, never to the caller:
		// err.Error() often contains internal IPs, ports and hostnames
		// ("dial tcp 10.1.2.3:11434: connect: connection refused"), which would leak
		// to tenants. Callers can use the X-Request-ID response header for support.
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			status, msg := classifyUpstreamError(err)

			log := logger.FromContext(r.Context())
			if status == statusClientClosedRequest {
				log.Info("client disconnected before upstream responded", "backend", backend)
			} else {
				log.Warn("upstream request failed", "backend", backend, "status", status, "err", err)
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
		},
	}

	p.proxies[backend] = rp
	return rp, nil
}

// statusClientClosedRequest is nginx's conventional 499: the client closed the connection before the server responded.
const statusClientClosedRequest = 499

// classifyUpstreamError maps an underlying error to a public status code and fixed message.
//   - client cancellation -> 499 (not an upstream fault; must not pollute 5xx alerts)
//   - timeouts (context deadline, dial timeout) -> 504
//   - everything else (connection refused, DNS failure, TLS errors, ...) -> 502
func classifyUpstreamError(err error) (int, string) {
	if errors.Is(err, context.Canceled) {
		return statusClientClosedRequest, "client closed request"
	}
	var netErr net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()) {
		return http.StatusGatewayTimeout, "upstream backend timeout"
	}
	return http.StatusBadGateway, "upstream backend unavailable"
}
