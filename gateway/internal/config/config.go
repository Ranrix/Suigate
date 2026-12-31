// Package config loads and parses config.yaml.
//
// Configuration loading lives in its own package, decoupled from business
// logic: main.go only calls config.Load() and does not care how YAML is parsed.
package config

import (
	"fmt"
	"net/url"
	"os"
	"strings"

	"gateway/internal/logger"

	"gopkg.in/yaml.v3"
)

// ServerConfig maps to the server section of the YAML file.
type ServerConfig struct {
	Port                int      `yaml:"port"`
	ReadTimeoutSeconds  int      `yaml:"read_timeout_seconds"`
	WriteTimeoutSeconds int      `yaml:"write_timeout_seconds"`
	MaxBodyBytes        int64    `yaml:"max_body_bytes"`
	TrustedProxies      []string `yaml:"trusted_proxies"` // Trusted proxy IPs/CIDRs; empty = trust no proxy

	StreamWriteTimeoutSeconds int `yaml:"stream_write_timeout_seconds"` // Max wait for a single streaming write; 0 = default 30
	MaxStreamSeconds          int `yaml:"max_stream_seconds"`           // Total duration cap for a single stream; 0 = default 900
	DrainSeconds              int `yaml:"drain_seconds"`                // Wait for traffic to drain after SIGTERM; 0 = default 5
	ShutdownGraceSeconds      int `yaml:"shutdown_grace_seconds"`       // Max wait for in-flight requests; 0 = max_stream + 30
	ExpectedReplicas          int `yaml:"expected_replicas"`
}

// RedisConfig maps to the redis section of the YAML file.
type RedisConfig struct {
	Addr           string `yaml:"addr"`
	Password       string `yaml:"password"`
	DB             int    `yaml:"db"`
	DialTimeoutMs  int    `yaml:"dial_timeout_ms"`
	ReadTimeoutMs  int    `yaml:"read_timeout_ms"`
	WriteTimeoutMs int    `yaml:"write_timeout_ms"`
	PoolSize       int    `yaml:"pool_size"`
}

// PostgresConfig maps to the postgres section of the YAML file.
type PostgresConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBName   string `yaml:"dbname"`
	SSLMode  string `yaml:"sslmode"` // disable for local development; production should use require or stricter
}

// UsageConfig controls the local durable outbox used to persist usage records
// while PostgreSQL is unavailable.
type UsageConfig struct {
	SpoolPath string `yaml:"spool_path"`
}

// ModelRegistryConfig enables routing from the model/provider tables managed by Admin.
type ModelRegistryConfig struct {
	Enabled                bool   `yaml:"enabled"`
	DSN                    string `yaml:"dsn"`
	RefreshIntervalSeconds int    `yaml:"refresh_interval_seconds"`
}

// UpstreamConfig maps to the upstream section: connections and timeouts to model backends.
// Zero-valued fields fall back to the defaults in proxy.TransportConfig.
type UpstreamConfig struct {
	DialTimeoutMs                int `yaml:"dial_timeout_ms"`
	ResponseHeaderTimeoutSeconds int `yaml:"response_header_timeout_seconds"`
	StreamIdleTimeoutSeconds     int `yaml:"stream_idle_timeout_seconds"` // Max time without upstream data during streaming; 0 = disabled
	IdleConnTimeoutSeconds       int `yaml:"idle_conn_timeout_seconds"`
	MaxIdleConnsPerHost          int `yaml:"max_idle_conns_per_host"`
	MaxConnsPerHost              int `yaml:"max_conns_per_host"`
}

// DSN builds a connection string understood by the pgx connection pool.
// Keeping DSN formatting inside the config package means callers only call
// cfg.Postgres.DSN() without knowing the format. url.URL is used so that
// special characters in credentials are escaped correctly.
func (p PostgresConfig) DSN() string {
	u := &url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(p.User, p.Password),
		Host:     fmt.Sprintf("%s:%d", p.Host, p.Port),
		Path:     "/" + p.DBName,
		RawQuery: "sslmode=" + url.QueryEscape(p.SSLMode),
	}
	return u.String()
}

// LogConfig maps to the log section of the YAML file.
//
// A type alias is used instead of a separate struct with the same shape: only
// the logger package knows the valid levels and formats (and validates them).
// Two copies would eventually drift, e.g. a field added to the config file that
// the logger does not recognize. With an alias, the parsed config can be passed
// directly to logger.New.
type LogConfig = logger.Config

// ModelConfig maps to each entry of the models list.
type ModelConfig struct {
	Name    string `yaml:"name"`
	Backend string `yaml:"backend"`
}

// Config is the top-level structure of the parsed configuration file.
// There is intentionally no tenants field: tenant master data lives in
// PostgreSQL (see internal/pgstore). Runtime config only covers which
// infrastructure to connect to and the model routing table.
type Config struct {
	Server        ServerConfig        `yaml:"server"`
	Log           LogConfig           `yaml:"log"`
	Redis         RedisConfig         `yaml:"redis"`
	Postgres      PostgresConfig      `yaml:"postgres"`
	Usage         UsageConfig         `yaml:"usage"`
	ModelRegistry ModelRegistryConfig `yaml:"model_registry"`
	Models        []ModelConfig       `yaml:"models"`

	Upstream UpstreamConfig `yaml:"upstream"`
}

// Load reads and parses the YAML configuration file at path.
// Usage: cfg, err := config.Load("config/config.yaml")
//
// Flow: load .env (if present) -> read YAML -> expand ${VAR} references -> validate.
// .env is loaded before expansion so that secrets can live in .env while the
// YAML only contains placeholders, keeping the YAML safe to commit.
func Load(path string) (*Config, error) {
	if err := LoadDotEnv(EnvFilePath()); err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	expanded := expandEnvRefs(string(data))
	// Safety net: a remaining "${" means an unsupported reference syntax
	// (e.g. ${VAR-x} instead of ${VAR:-x}). Fail at startup rather than
	// running with an unexpected value.
	if strings.Contains(expanded, "${") {
		return nil, fmt.Errorf("config file %s contains unresolvable variable references; use ${VAR} or ${VAR:-default}", path)
	}

	var cfg Config
	decoder := yaml.NewDecoder(strings.NewReader(expanded))
	// KnownFields(true): fail on YAML fields that do not exist on the struct.
	//
	// By default unknown fields are silently ignored, which is dangerous during
	// config migrations: tenant config has moved to PostgreSQL, so editing
	// daily_cap in config.yaml would have no effect and no warning. Failing
	// at startup is preferable to silently ignoring settings.
	decoder.KnownFields(true)

	if err := decoder.Decode(&cfg); err != nil {
		if strings.Contains(err.Error(), "tenants") {
			return nil, fmt.Errorf("failed to parse config file: %w"+
				" (hint: tenant configuration has moved to PostgreSQL and is no longer read from config.yaml; "+
				"use cmd/seed to import it or edit the database directly)", err)
		}
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &cfg, nil
}

// validate performs basic sanity checks on the configuration so that
// misconfiguration fails fast at startup instead of midway through operation.
func (c *Config) validate() error {
	if c.Server.Port == 0 {
		return fmt.Errorf("server.port must not be empty")
	}
	if c.Redis.Addr == "" {
		return fmt.Errorf("redis.addr must not be empty")
	}
	if c.Postgres.Host == "" || c.Postgres.DBName == "" {
		return fmt.Errorf("postgres.host and postgres.dbname must not be empty")
	}
	if err := validateTrustedProxies(c.Server.TrustedProxies); err != nil {
		return err
	}
	if err := validateNonNegative(map[string]int{
		"server.write_timeout_seconds":             c.Server.WriteTimeoutSeconds,
		"server.stream_write_timeout_seconds":      c.Server.StreamWriteTimeoutSeconds,
		"server.max_stream_seconds":                c.Server.MaxStreamSeconds,
		"server.drain_seconds":                     c.Server.DrainSeconds,
		"server.shutdown_grace_seconds":            c.Server.ShutdownGraceSeconds,
		"server.expected_replicas":                 c.Server.ExpectedReplicas,
		"upstream.dial_timeout_ms":                 c.Upstream.DialTimeoutMs,
		"upstream.response_header_timeout_seconds": c.Upstream.ResponseHeaderTimeoutSeconds,
		"upstream.stream_idle_timeout_seconds":     c.Upstream.StreamIdleTimeoutSeconds,
		"upstream.idle_conn_timeout_seconds":       c.Upstream.IdleConnTimeoutSeconds,
		"upstream.max_idle_conns_per_host":         c.Upstream.MaxIdleConnsPerHost,
		"upstream.max_conns_per_host":              c.Upstream.MaxConnsPerHost,
	}); err != nil {
		return err
	}
	if c.ModelRegistry.RefreshIntervalSeconds < 0 {
		return fmt.Errorf("model_registry.refresh_interval_seconds must be non-negative")
	}
	if len(c.Models) == 0 && !c.ModelRegistry.Enabled {
		return fmt.Errorf("at least one model route must be configured")
	}
	return nil
}
