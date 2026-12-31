// Package auth defines the Tenant domain object and the shared authentication error.
//
// API keys are used instead of JWTs because the use case is long-lived service-to-service
// calls, not user login. The gateway needs to look up the tenant's rate-limit and quota
// configuration, not verify claims in a signed token.
//
// History: this package previously contained an in-memory Store (map[apiKey]*Tenant). It was
// removed after tenant data moved to PostgreSQL; only the domain object and errors remain.
// The old implementation is archived for reference in docs/legacy-inmemory-examples.md.
package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

// HashAPIKey returns the stable identifier stored in PostgreSQL for an API key.
// Callers use the hash for metering and diagnostics; plaintext keys are never stored.
func HashAPIKey(apiKey string) string {
	sum := sha256.Sum256([]byte(apiKey))
	return hex.EncodeToString(sum[:])
}

// Tenant describes a client system that accesses the gateway (e.g. an order management system).
type Tenant struct {
	ID       string
	Name     string
	RPS      float64 // rate limit: requests allowed per second
	Burst    int     // rate limit: token bucket burst capacity
	DailyCap int     // quota: maximum calls per day
}

// ErrTenantNotFound indicates no valid tenant exists for the given API key
// (the key does not exist, has been revoked, or its tenant is suspended).
// pgstore.TenantStore.Lookup produces this error and middleware.AuthMiddleware consumes it.
var ErrTenantNotFound = errors.New("tenant not found")
