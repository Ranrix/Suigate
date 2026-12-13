package middleware

import (
	"net/http"
	"strings"

	"gateway/internal/router"

	"github.com/gin-gonic/gin"
)

// EndpointMiddleware only allows whitelisted method + path combinations and
// rejects everything else before the body is read or quota is charged.
//
// Position in the chain: Auth -> RateLimit -> Endpoint -> Routing -> Quota.
//   - After Auth: unauthenticated callers cannot learn which paths exist; they
//     always get 401 first.
//   - After RateLimit: keeps the "every request reaching the gateway consumes
//     capacity" semantics, so scanning paths like /api/pull with a valid key is
//     still rate limited.
//   - Before Routing/Quota: rejected requests neither read the body nor
//     consume quota.
func EndpointMiddleware(policy *router.EndpointPolicy) gin.HandlerFunc {
	return func(c *gin.Context) {
		verdict, allowed := policy.Check(c.Request.Method, c.Request.URL.Path)
		if verdict == router.Allowed {
			c.Next()
			return
		}

		// Requests to non-exposed endpoints are usually probing or misuse and
		// worth logging. Log tenant, method and path only, never the key.
		attrs := []any{"method", c.Request.Method, "path", c.Request.URL.Path}
		if tenant, ok := tenantFromContext(c); ok {
			attrs = append(attrs, "tenant", tenant.ID)
		}
		loggerFromContext(c).Warn("request to non-exposed endpoint", attrs...)

		if verdict == router.MethodNotAllowed {
			c.Header("Allow", strings.Join(allowed, ", "))
			c.AbortWithStatusJSON(http.StatusMethodNotAllowed, gin.H{"error": "method not allowed"})
			return
		}
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "endpoint not found"})
	}
}
