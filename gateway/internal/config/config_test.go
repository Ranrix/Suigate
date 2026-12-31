package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeFile writes content into a temp directory and returns the file path.
func writeFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	return path
}

// testYAML is a minimal runnable config; the two %s placeholders are redis.addr
// and redis.password, which are where interpolation behavior is tested.
func testYAML(addr, password string) string {
	return fmt.Sprintf(`
server:
  port: 8080
redis:
  addr: %s
  password: %s
postgres:
  host: db
  port: 5432
  user: u
  password: p
  dbname: d
  sslmode: disable
models:
  - name: m
    backend: http://localhost:1
`, addr, password)
}

func TestLoadExpandsEnvRefs(t *testing.T) {
	// Set environment variables take precedence; unset ones fall back to ${VAR:-default}
	t.Setenv("GW_TEST_REDIS_ADDR", "10.0.0.1:6380")
	os.Unsetenv("GW_TEST_REDIS_PASS")

	path := writeFile(t, "config.yaml", testYAML("${GW_TEST_REDIS_ADDR:-localhost:6379}", "${GW_TEST_REDIS_PASS:-}"))

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.Redis.Addr != "10.0.0.1:6380" {
		t.Errorf("environment variable should take precedence, got addr=%q", cfg.Redis.Addr)
	}
	if cfg.Redis.Password != "" {
		t.Errorf("unset environment variable should use the default (empty string), got password=%q", cfg.Redis.Password)
	}
}

func TestLoadUsesDefaultWhenEnvMissing(t *testing.T) {
	os.Unsetenv("GW_TEST_ABSENT")
	path := writeFile(t, "config.yaml", testYAML("${GW_TEST_ABSENT:-localhost:6379}", ""))

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.Redis.Addr != "localhost:6379" {
		t.Errorf("expected default localhost:6379, got %q", cfg.Redis.Addr)
	}
}

func TestLoadRejectsMalformedReference(t *testing.T) {
	// ${VAR-x} is not supported syntax and must fail at startup rather than
	// continuing with an unexpected value (a missing hyphen can cause an outage).
	path := writeFile(t, "config.yaml", testYAML("${GW_TEST_BAD-x}", ""))

	_, err := Load(path)
	if err == nil {
		t.Fatal("expected an error, but loading succeeded")
	}
	if !strings.Contains(err.Error(), "unresolvable variable references") {
		t.Errorf("expected an unresolvable variable reference error, got: %v", err)
	}
}

func TestLoadRejectsTenantSection(t *testing.T) {
	// Tenant data has moved to PostgreSQL; a tenants section indicates a legacy config.
	// Silently ignoring it is worse than failing: users would assume editing YAML changes tenant limits.
	path := writeFile(t, "config.yaml", testYAML("localhost:6379", "")+`
tenants:
  - id: t1
    api_key: k1
`)
	_, err := Load(path)
	if err == nil {
		t.Fatal("legacy tenants config should be rejected, but loading succeeded")
	}
	if !strings.Contains(err.Error(), "tenants") {
		t.Errorf("error should indicate tenants is deprecated, got: %v", err)
	}
}

func TestLoadDotEnvKeepsExistingEnv(t *testing.T) {
	envPath := writeFile(t, ".env", "GW_TEST_FROM_FILE=file-value\nGW_TEST_EXISTING_ENV=file-value\n")
	t.Setenv("GW_TEST_EXISTING_ENV", "env-value")
	os.Unsetenv("GW_TEST_FROM_FILE")

	if err := LoadDotEnv(envPath); err != nil {
		t.Fatalf("LoadDotEnv failed: %v", err)
	}
	if got := os.Getenv("GW_TEST_FROM_FILE"); got != "file-value" {
		t.Errorf("new variable from .env should be loaded, got %q", got)
	}
	// Key security property: environment variables (injected from Secrets in production) take precedence over .env
	if got := os.Getenv("GW_TEST_EXISTING_ENV"); got != "env-value" {
		t.Errorf("existing environment variable should not be overridden by .env, got %q", got)
	}
}

func TestLoadDotEnvMissingFileIsNotAnError(t *testing.T) {
	if err := LoadDotEnv(filepath.Join(t.TempDir(), "does-not-exist.env")); err != nil {
		t.Errorf("missing file should not be an error (production has no .env), got: %v", err)
	}
}

func TestPostgresDSNEscapesCredentials(t *testing.T) {
	p := PostgresConfig{
		Host: "db.internal", Port: 6432, User: "user@corp", Password: "p@ss:w/rd", DBName: "gw", SSLMode: "require",
	}
	got := p.DSN()
	want := "postgres://user%40corp:p%40ss%3Aw%2Frd@db.internal:6432/gw?sslmode=require"
	if got != want {
		t.Errorf("DSN escaping is incorrect\n got=%s\nwant=%s", got, want)
	}
}
