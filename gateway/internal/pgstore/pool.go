// Package pgstore handles PostgreSQL persistence: connection pool creation and tenant/API key reads and writes.
// Like internal/redisclient, it is infrastructure code in its own package; business logic
// (the auth middleware) depends only on the methods exposed by TenantStore.
package pgstore

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPool creates a connection pool and pings it immediately.
// pgxpool.New only parses the DSN and constructs the pool without connecting; pinging at
// startup surfaces problems such as an unreachable database, wrong password, or wrong
// database name at startup instead of on the first production request.
func NewPool(dsn string) (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to create PostgreSQL connection pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}

	return pool, nil
}
