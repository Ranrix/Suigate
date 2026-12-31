// Package logger creates structured loggers and supports attaching a logger to a context.
//
// Why not the standard log package or fmt.Printf:
//   - Structured logs (key=value or JSON) can be ingested by log platforms and queried
//     by field (e.g. "all logs for a request_id", "all errors for tenant-a").
//   - Levels allow tuning noise per environment: full debug locally, info and above in production.
//   - With the logger stored in the context, lower-level packages that know nothing about gin
//     (pgstore, ratelimit) automatically include request_id without threading parameters through.
package logger

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"
)

// Config maps to the log section of the YAML config.
type Config struct {
	Level  string `yaml:"level"`  // debug / info / warn / error; empty means info
	Format string `yaml:"format"` // text (human-readable) / json (log ingestion); empty means text
}

// New creates a logger from the config. Invalid values return an error (fail fast)
// instead of silently falling back to defaults: getting text output after setting
// LOG_FORMAT=josn is much harder to debug than a startup failure.
func New(cfg Config) (*slog.Logger, error) {
	level, err := parseLevel(cfg.Level)
	if err != nil {
		return nil, err
	}

	opts := &slog.HandlerOptions{Level: level}

	var handler slog.Handler
	switch strings.ToLower(strings.TrimSpace(cfg.Format)) {
	case "", "text":
		handler = slog.NewTextHandler(os.Stdout, opts)
	case "json":
		handler = slog.NewJSONHandler(os.Stdout, opts)
	default:
		return nil, fmt.Errorf("unsupported log format %q (allowed: text, json)", cfg.Format)
	}

	return slog.New(handler), nil
}

// parseLevel converts a level string to slog.Level.
func parseLevel(s string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "info":
		return slog.LevelInfo, nil
	case "debug":
		return slog.LevelDebug, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("unsupported log level %q (allowed: debug, info, warn, error)", s)
	}
}

// ctxKey is the private key type for storing the logger in a context.
// An empty struct type (rather than a string) avoids collisions with keys from
// other packages; this is the idiomatic Go approach for context values.
type ctxKey struct{}

// IntoContext stores a logger (with its attached fields) in the context.
func IntoContext(ctx context.Context, l *slog.Logger) context.Context {
	return context.WithValue(ctx, ctxKey{}, l)
}

// FromContext returns the logger stored in the context, or the global default logger.
//
// Lower-level packages (pgstore, ratelimit) should use this rather than calling slog.Warn
// directly, so that warnings triggered by a request (e.g. cache fallbacks) automatically
// carry that request's request_id and tenant, allowing the full request trace to be
// retrieved by request_id.
func FromContext(ctx context.Context) *slog.Logger {
	if ctx != nil {
		if l, ok := ctx.Value(ctxKey{}).(*slog.Logger); ok && l != nil {
			return l
		}
	}
	return slog.Default()
}
