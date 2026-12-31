// Package modelregistry loads the active model-to-provider routes managed by Admin.
package modelregistry

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"strings"
	"time"

	"gateway/internal/router"
	"github.com/jackc/pgx/v5/pgxpool"
)

const routeQuery = `
SELECT
       model.model_id,
       mapping.id,
       provider.endpoint,
       mapping.provider_model_id,
       provider.credential_ciphertext,
       provider.credential_nonce,
       mapping.priority,
       mapping.weight
FROM sui_ai_models AS model
JOIN sui_ai_model_mappings AS mapping ON mapping.model_id = model.id
JOIN sui_ai_providers AS provider ON provider.id = mapping.provider_id
WHERE model.enabled = TRUE AND mapping.enabled = TRUE AND provider.enabled = TRUE
ORDER BY model.model_id, mapping.priority ASC, mapping.created_at ASC, mapping.id ASC`

// Registry periodically refreshes a router from enabled rows in Admin's database.
type Registry struct {
	pool     *pgxpool.Pool
	router   *router.Router
	interval time.Duration
}

func New(ctx context.Context, dsn string, rt *router.Router, interval time.Duration) (*Registry, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("create model registry pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connect to model registry database: %w", err)
	}
	if interval <= 0 {
		interval = 10 * time.Second
	}
	return &Registry{pool: pool, router: rt, interval: interval}, nil
}

// Refresh loads the full route snapshot and swaps it into memory only after every
// row has been validated and its optional credential decrypted successfully.
func (r *Registry) Refresh(ctx context.Context) (int, bool, error) {
	rows, err := r.pool.Query(ctx, routeQuery)
	if err != nil {
		return 0, false, fmt.Errorf("query model routes: %w", err)
	}
	defer rows.Close()
	routes := make(map[string][]router.ModelRoute)
	for rows.Next() {
		var modelID, mappingID, endpoint, upstreamModel string
		var ciphertext, nonce []byte
		var priority, weight int
		if err := rows.Scan(&modelID, &mappingID, &endpoint, &upstreamModel, &ciphertext, &nonce, &priority, &weight); err != nil {
			return 0, false, fmt.Errorf("scan model route: %w", err)
		}
		route, err := makeRoute(endpoint, upstreamModel, ciphertext, nonce)
		if err != nil {
			return 0, false, fmt.Errorf("model %q: %w", modelID, err)
		}
		route.ID, route.Priority, route.Weight = mappingID, priority, weight
		routes[modelID] = append(routes[modelID], route)
	}
	if err := rows.Err(); err != nil {
		return 0, false, fmt.Errorf("read model routes: %w", err)
	}
	changed := r.router.Replace(routes)
	return len(routes), changed, nil
}

// Run refreshes the route snapshot until ctx is canceled. Failed refreshes keep
// the last known good snapshot, so transient database issues do not erase routes.
func (r *Registry) Run(ctx context.Context) {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			refreshCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			count, changed, err := r.Refresh(refreshCtx)
			cancel()
			if err != nil {
				slog.Error("model route refresh failed; keeping previous snapshot", "err", err)
			} else if changed {
				slog.Info("model routes changed", "count", count)
			} else {
				slog.Debug("model routes refreshed", "count", count)
			}
		}
	}
}

func (r *Registry) Close() { r.pool.Close() }

func makeRoute(endpoint, upstreamModel string, ciphertext, nonce []byte) (router.ModelRoute, error) {
	parsed, err := url.Parse(strings.TrimSpace(endpoint))
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return router.ModelRoute{}, errors.New("invalid Provider endpoint")
	}
	credential, err := decryptCredential(ciphertext, nonce)
	if err != nil {
		return router.ModelRoute{}, err
	}
	backend := parsed.Scheme + "://" + parsed.Host
	authorization := ""
	if credential != "" {
		authorization = "Bearer " + credential
	}
	return router.ModelRoute{Backend: backend, PathPrefix: strings.TrimRight(parsed.Path, "/"), UpstreamModel: upstreamModel, Authorization: authorization}, nil
}

func decryptCredential(ciphertext, nonce []byte) (string, error) {
	if len(ciphertext) == 0 {
		return "", nil
	}
	encoded := strings.TrimSpace(os.Getenv("PROVIDER_CREDENTIAL_KEY"))
	if encoded == "" {
		return "", errors.New("PROVIDER_CREDENTIAL_KEY is required for configured Provider credentials")
	}
	key, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(key) != 32 {
		return "", errors.New("PROVIDER_CREDENTIAL_KEY must be base64-encoded 32-byte key material")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(nonce) != gcm.NonceSize() {
		return "", errors.New("invalid Provider credential nonce")
	}
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", errors.New("could not decrypt Provider credential")
	}
	return string(plaintext), nil
}
