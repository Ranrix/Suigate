// Authentication middleware.
//
// This validates API keys, not JWTs.
//   - JWTs suit identity verification: the token carries a signature and can be
//     verified without a database lookup.
//   - API keys suit configuration lookup: the gateway needs the tenant's rate
//     limit and quota settings, which are dynamic data that a token alone
//     cannot provide, so a lookup is required.
//
// The two are not competing alternatives; they solve different problems.
package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"gateway/internal/auth"
	"gateway/internal/metrics"

	"github.com/gin-gonic/gin"
)

// TenantLookup is the interface the auth middleware depends on, rather than the
// concrete pgstore.TenantStore type.
//
// Depending on an interface instead of a concrete implementation means:
// 1) the middleware package does not import pgstore, avoiding coupling;
// 2) unit tests can pass a mock instead of connecting to PostgreSQL;
// 3) the tenant store can be replaced without changing middleware code, as
// long as the new implementation satisfies this interface.
type TenantLookup interface {
	Lookup(ctx context.Context, apiKey string) (*auth.Tenant, error)
}

// AuthMiddleware validates the API key in the request header and stores the
// matching tenant in the context. If the key is missing, malformed, or unknown,
// it responds with 401 and aborts the chain (c.Abort* methods).
func AuthMiddleware(store TenantLookup, m *metrics.Metrics) gin.HandlerFunc {
	return func(c *gin.Context) {
		log := loggerFromContext(c)

		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			m.IncAuthFailure(metrics.ReasonMissingToken)
			// Auth failures are logged at Warn: a single one is noise, but a
			// sudden spike indicates key scanning or a misconfigured caller,
			// which the gateway_auth_failures_total metric makes visible.
			log.Warn("authentication failed", "reason", metrics.ReasonMissingToken, "path", c.Request.URL.Path)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "missing or malformed authorization header",
			})
			return
		}
		key := strings.TrimPrefix(header, "Bearer ")

		tenant, err := store.Lookup(c.Request.Context(), key)
		if err != nil {
			if errors.Is(err, auth.ErrTenantNotFound) {
				m.IncAuthFailure(metrics.ReasonInvalidKey)
				// Never log the key itself (a leaked log is a leaked secret);
				// log only traceable info such as the client IP.
				log.Warn("authentication failed", "reason", metrics.ReasonInvalidKey, "client_ip", c.ClientIP())
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
					"error": "invalid api key",
				})
				return
			}

			// The auth path must fail closed, the opposite of the fail-open
			// policy in the rate limit/quota middleware. A failed rate limiter
			// at worst lets a few extra requests through, which is acceptable;
			// allowing requests when the auth lookup fails would open a
			// backdoor, letting anyone through during a database outage.
			// Lookup errors therefore reject the request with 503, meaning the
			// auth service is temporarily unavailable rather than the key being
			// invalid.
			m.IncAuthFailure(metrics.ReasonStoreUnavailable)
			log.Error("auth service unavailable, request rejected (fail-closed)", "err", err)
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"error":      "auth service temporarily unavailable",
				"request_id": requestIDFromContext(c),
			})
			return
		}

		c.Set(TenantContextKey, tenant)
		c.Set(APIKeyHashContextKey, auth.HashAPIKey(key))
		c.Next()
	}
}
