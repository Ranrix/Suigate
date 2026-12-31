// Package redisclient creates and manages Redis connections.
// It is a separate package to keep infrastructure code (pool settings, health checks) apart
// from business logic (rate limiting and quota algorithms); main.go just calls New().
package redisclient

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type Config struct {
	Addr         string // e.g. "localhost:6379"
	Password     string
	DB           int
	DialTimeout  time.Duration
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	PoolSize     int
}

// FromSettings builds a client from raw config-file fields, so main.go and cmd/seed
// share the same mapping logic.
//
// Without this, each caller would convert milliseconds to time.Duration separately, which
// easily leads to inconsistencies (e.g. the gateway using a 2s timeout while the seed tool
// uses the default). Centralizing the mapping guarantees both binaries behave the same.
// Passing 0 leaves a value unset so go-redis uses its own default.
func FromSettings(addr, password string, db, dialTimeoutMs, readTimeoutMs, writeTimeoutMs, poolSize int) (*redis.Client, error) {
	return New(Config{
		Addr:         addr,
		Password:     password,
		DB:           db,
		DialTimeout:  time.Duration(dialTimeoutMs) * time.Millisecond,
		ReadTimeout:  time.Duration(readTimeoutMs) * time.Millisecond,
		WriteTimeout: time.Duration(writeTimeoutMs) * time.Millisecond,
		PoolSize:     poolSize,
	})
}

// New creates a Redis client and immediately sends a PING to verify connectivity.
// go-redis's NewClient only constructs the client and does not connect, so a misconfiguration
// (e.g. a wrong address) would otherwise surface only on first use. Pinging at startup exposes
// configuration errors when the service starts rather than when production traffic arrives.
func New(cfg Config) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         cfg.Addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		DialTimeout:  cfg.DialTimeout,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		PoolSize:     cfg.PoolSize,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis (%s): %w", cfg.Addr, err)
	}

	return client, nil
}
