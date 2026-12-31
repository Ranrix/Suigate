package proxy

import (
	"net"
	"net/http"
	"time"
)

// TransportConfig holds connection pool and timeout settings for model backends.
// Zero-valued fields use the defaults noted below.
type TransportConfig struct {
	DialTimeout           time.Duration // dial timeout, default 3s
	KeepAlive             time.Duration // TCP keepalive interval, default 30s
	TLSHandshakeTimeout   time.Duration // TLS handshake timeout, default 5s
	ResponseHeaderTimeout time.Duration // max wait from request sent to response headers, default 300s (see below)
	IdleConnTimeout       time.Duration // idle connection lifetime, default 90s
	MaxIdleConns          int           // global idle connection limit, default 256
	MaxIdleConnsPerHost   int           // per-backend idle connection limit, default 64
	MaxConnsPerHost       int           // per-backend total connection limit, default 0 (unlimited)
}

func (c TransportConfig) withDefaults() TransportConfig {
	if c.DialTimeout <= 0 {
		c.DialTimeout = 3 * time.Second
	}
	if c.KeepAlive <= 0 {
		c.KeepAlive = 30 * time.Second
	}
	if c.TLSHandshakeTimeout <= 0 {
		c.TLSHandshakeTimeout = 5 * time.Second
	}
	if c.ResponseHeaderTimeout <= 0 {
		c.ResponseHeaderTimeout = 300 * time.Second
	}
	if c.IdleConnTimeout <= 0 {
		c.IdleConnTimeout = 90 * time.Second
	}
	if c.MaxIdleConns <= 0 {
		c.MaxIdleConns = 256
	}
	if c.MaxIdleConnsPerHost <= 0 {
		c.MaxIdleConnsPerHost = 64
	}
	return c
}

// NewTransport builds a Transport suited to long-lived, streaming connections to a few backends.
//
// Differences from http.DefaultTransport:
//   - MaxIdleConnsPerHost raised from 2 to 64: with the default, moderate concurrency
//     causes constant reconnects; gateway traffic concentrates on few backends, so
//     this is the most important knob;
//   - DisableCompression=true: by default Transport adds Accept-Encoding: gzip and
//     decompresses transparently, adding buffering to streams and dropping
//     Content-Encoding. The gateway should pass bodies through unchanged;
//   - Proxy=nil: backends are reached directly on the internal network and must not
//     be affected by HTTP_PROXY (a stray global proxy variable could reroute all
//     inference traffic and be hard to diagnose);
//   - DialTimeout set: fail fast (502) when a backend is down instead of waiting
//     for the OS TCP timeout.
//
// On ResponseHeaderTimeout: streaming requests get headers with the first token,
// but stream:false requests only get headers after generation completes, so it
// must be >= the longest allowed generation. The 300s default matches write_timeout;
// tighten non-streaming requests per route rather than lowering this global value.
func NewTransport(c TransportConfig) *http.Transport {
	c = c.withDefaults()
	dialer := &net.Dialer{Timeout: c.DialTimeout, KeepAlive: c.KeepAlive}

	return &http.Transport{
		Proxy:                 nil,
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true, // must be enabled explicitly with a custom DialContext for https backends to negotiate h2
		TLSHandshakeTimeout:   c.TLSHandshakeTimeout,
		ResponseHeaderTimeout: c.ResponseHeaderTimeout,
		ExpectContinueTimeout: time.Second,
		IdleConnTimeout:       c.IdleConnTimeout,
		MaxIdleConns:          c.MaxIdleConns,
		MaxIdleConnsPerHost:   c.MaxIdleConnsPerHost,
		MaxConnsPerHost:       c.MaxConnsPerHost,
		DisableCompression:    true,
	}
}
