// Core tenant lookup implementation using the cache-aside pattern.
//
// The auth path is hit on every request, so querying PostgreSQL each time would not scale
// in terms of connections or latency; a Redis cache sits in front of it.
// Caching strategy:
//  1. Check Redis: tenant:{hash of api_key} -> on a hit, use it without touching the database.
//  2. On a miss: query PostgreSQL and write the result back to Redis (with a TTL).
//  3. Not found (key missing or revoked): cache a "not found" marker with a short TTL so that
//     repeated retries with invalid keys do not all hit the database (cache penetration).
package pgstore

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"gateway/internal/auth"
	"gateway/internal/logger"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

const (
	cacheKeyPrefix   = "tenant:"
	cacheTTL         = 5 * time.Minute  // TTL for positive cache entries
	negativeCacheTTL = 10 * time.Second // TTL for the "not found" marker, preventing cache penetration
	negativeMarker   = "__NOT_FOUND__"
)

type TenantStore struct {
	pool  *pgxpool.Pool
	redis *redis.Client
}

func NewTenantStore(pool *pgxpool.Pool, redisClient *redis.Client) *TenantStore {
	return &TenantStore{pool: pool, redis: redisClient}
}

// hashKey returns the SHA-256 hash of an API key. Only hashes are stored in the database
// and cache, never plaintext keys, so a leak of either does not expose the original keys.
func hashKey(apiKey string) string {
	sum := sha256.Sum256([]byte(apiKey))
	return hex.EncodeToString(sum[:])
}

// Lookup implements middleware.TenantLookup and is called by AuthMiddleware.
// It only exposes "which tenant owns this key"; callers do not need to know whether
// the result came from Redis or the database.
func (s *TenantStore) Lookup(ctx context.Context, apiKey string) (*auth.Tenant, error) {
	hash := hashKey(apiKey)
	cacheKey := cacheKeyPrefix + hash

	// ---------- Step 1: check the Redis cache ----------
	cached, err := s.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		if cached == negativeMarker {
			return nil, auth.ErrTenantNotFound
		}
		var tenant auth.Tenant
		if jsonErr := json.Unmarshal([]byte(cached), &tenant); jsonErr != nil {
			// Corrupted cache data should not fail the request; treat it as a miss
			// and query the database for the correct result.
			// ctx comes from the request, so this log automatically includes request_id
			// and tenant info (see how middleware stores the logger in the context).
			logger.FromContext(ctx).Warn("failed to parse tenant cache entry, falling back to database", "err", jsonErr)
		} else {
			return &tenant, nil
		}
	} else if !errors.Is(err, redis.Nil) {
		// A real Redis error (e.g. connection failure, not a missing key): fall back to
		// the database instead of failing. The cache is only an optimization, so its
		// unavailability should not cause authentication to fail.
		logger.FromContext(ctx).Warn("failed to query tenant cache, falling back to database", "err", err)
	}

	// ---------- Step 2: cache miss, query PostgreSQL ----------
	tenant, err := s.queryFromDB(ctx, hash)
	if err != nil {
		if errors.Is(err, auth.ErrTenantNotFound) {
			// Cache the miss as well (negative caching) so invalid keys do not repeatedly hit the database
			_ = s.redis.Set(ctx, cacheKey, negativeMarker, negativeCacheTTL).Err()
			return nil, auth.ErrTenantNotFound
		}
		// A real database error (e.g. connection failure) is propagated so the middleware
		// can decide how to handle it (authentication should fail closed and reject the request)
		return nil, fmt.Errorf("failed to query database: %w", err)
	}

	// ---------- Step 3: write the result back to the cache for subsequent requests ----------
	if data, marshalErr := json.Marshal(tenant); marshalErr == nil {
		if setErr := s.redis.Set(ctx, cacheKey, data, cacheTTL).Err(); setErr != nil {
			// A cache write failure does not affect this request; the next request will just query the database again
			logger.FromContext(ctx).Warn("failed to write tenant cache entry", "err", setErr)
		}
	}

	return tenant, nil
}

// queryFromDB queries PostgreSQL for the active tenant matching the given key hash.
// The query checks three conditions at once: the key exists, it is not revoked, and the
// tenant is active. If any fails, "not found" is returned and callers treat it uniformly
// as an authentication failure.
func (s *TenantStore) queryFromDB(ctx context.Context, keyHash string) (*auth.Tenant, error) {
	const query = `
		SELECT t.id, t.name, t.rps, t.burst, t.daily_cap
		FROM sui_api_keys k
		JOIN sui_tenants t ON t.id = k.tenant_id
		WHERE k.key_hash = $1
		  AND k.revoked_at IS NULL
		  AND t.status = 'active'
	`

	var t auth.Tenant
	err := s.pool.QueryRow(ctx, query, keyHash).Scan(&t.ID, &t.Name, &t.RPS, &t.Burst, &t.DailyCap)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, auth.ErrTenantNotFound
		}
		return nil, err
	}
	return &t, nil
}

// InvalidateCache deletes the cache entry for an API key.
// Without explicit invalidation, a revoked key would keep passing authentication for up to
// cacheTTL (5 minutes), which is unacceptable for security. Revocation must always be
// paired with cache invalidation.
func (s *TenantStore) InvalidateCache(ctx context.Context, apiKey string) error {
	cacheKey := cacheKeyPrefix + hashKey(apiKey)
	return s.redis.Del(ctx, cacheKey).Err()
}

// ---------- Administrative operations, used by cmd/seed or a future admin backend ----------

type CreateTenantInput struct {
	ID       string
	Name     string
	RPS      float64
	Burst    int
	DailyCap int
}

// CreateTenant creates a tenant. ON CONFLICT makes it idempotent so re-running the seed
// script updates existing rows to the latest values instead of failing.
func (s *TenantStore) CreateTenant(ctx context.Context, in CreateTenantInput) error {
	const query = `
		INSERT INTO sui_tenants (id, name, rps, burst, daily_cap)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE
		SET name = EXCLUDED.name,
		    rps = EXCLUDED.rps,
		    burst = EXCLUDED.burst,
		    daily_cap = EXCLUDED.daily_cap
	`
	_, err := s.pool.Exec(ctx, query, in.ID, in.Name, in.RPS, in.Burst, in.DailyCap)
	if err != nil {
		return fmt.Errorf("failed to create/update tenant: %w", err)
	}
	return nil
}

// RegisterAPIKey issues a new API key for a tenant (takes the plaintext key and stores its hash).
func (s *TenantStore) RegisterAPIKey(ctx context.Context, tenantID, apiKey, label string) error {
	const query = `
		INSERT INTO sui_api_keys (key_hash, tenant_id, label)
		VALUES ($1, $2, $3)
		ON CONFLICT (key_hash) DO NOTHING
	`
	_, err := s.pool.Exec(ctx, query, hashKey(apiKey), tenantID, label)
	if err != nil {
		return fmt.Errorf("failed to register API key: %w", err)
	}
	return nil
}

// RevokeAPIKey revokes a key: marks it in the database and invalidates the cache; both steps are required.
func (s *TenantStore) RevokeAPIKey(ctx context.Context, apiKey string) error {
	const query = `UPDATE sui_api_keys SET revoked_at = now() WHERE key_hash = $1 AND revoked_at IS NULL`
	_, err := s.pool.Exec(ctx, query, hashKey(apiKey))
	if err != nil {
		return fmt.Errorf("failed to revoke API key: %w", err)
	}
	return s.InvalidateCache(ctx, apiKey)
}
