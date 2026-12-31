package middleware

import (
	"log/slog"

	"gateway/internal/auth"

	"github.com/gin-gonic/gin"
)

// Keys for c.Set/c.Get are plain strings. Hand-writing literals like "tenant"
// or "backend" everywhere means a typo (e.g. "Tenant") goes unnoticed by the
// compiler and only shows up as c.Get returning false at runtime. Defining them
// once as constants eliminates this class of bug.
const (
	TenantContextKey       = "tenant" // holds *auth.Tenant
	APIKeyHashContextKey   = "api_key_hash"
	BackendContextKey      = "backend"       // holds the backend address (string) for this request
	ModelRouteContextKey   = "model_route"   // holds the resolved router.ModelRoute for this request
	StreamContextKey       = "stream"        // holds whether this inference request asked for SSE streaming
	IncludeUsageContextKey = "include_usage" // holds whether stream usage was requested upstream
	RequestIDContextKey    = "request_id"    // holds the unique request ID for log tracing
	LoggerContextKey       = "logger"        // holds the *slog.Logger carrying request_id
)

// tenantFromContext returns the tenant stored in the context by the auth
// middleware.
//
// It replaces bare type assertions such as
//
//	tenant := c.Get(TenantContextKey).(*auth.Tenant)
//
// If the middleware order is wrong (e.g. rate limiting before auth), there is
// no tenant in the context and such an assertion panics. RecoveryMiddleware
// keeps the process alive, but the client gets an opaque 500 and the logs a
// stack trace, which is costly to diagnose. Returning (value, ok) lets each
// caller report a clear "check middleware order" error.
func tenantFromContext(c *gin.Context) (*auth.Tenant, bool) {
	val, exists := c.Get(TenantContextKey)
	if !exists {
		return nil, false
	}
	tenant, ok := val.(*auth.Tenant)
	if !ok {
		return nil, false
	}
	return tenant, true
}

// loggerFromContext returns the logger RequestIDMiddleware stored in the
// context. It already carries the request_id field, so every log line is
// traceable to its request. It should always be present when the middleware
// order is correct; otherwise the default logger is returned.
func loggerFromContext(c *gin.Context) *slog.Logger {
	if val, exists := c.Get(LoggerContextKey); exists {
		if l, ok := val.(*slog.Logger); ok && l != nil {
			return l
		}
	}
	return slog.Default()
}
