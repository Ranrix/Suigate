// cmd/seed is a standalone CLI that writes the tenants and API keys defined in
// seed/tenants.yaml into PostgreSQL.
//
// Operational/admin tools live under cmd/. They share internal packages
// (pgstore, config) with the main gateway, but build into a separate
// executable that is not bundled into the gateway service.
//
// Secret boundary: plaintext API keys exist only in this tool's input file
// (seed/tenants.yaml) and in .env; the gateway's config file contains no plaintext keys.
//
// Usage:
//
//	go run ./cmd/seed -config config/config.yaml -seed seed/tenants.yaml
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"gateway/internal/config"
	"gateway/internal/pgstore"
	"gateway/internal/redisclient"

	"gopkg.in/yaml.v3"
)

// tenantSeed corresponds to one entry in seed/tenants.yaml.
//
// It is defined here rather than reusing a config package type because it is
// an import input format unrelated to the gateway's runtime configuration;
// putting it in config would suggest tenants are loaded from YAML at runtime.
type tenantSeed struct {
	ID       string  `yaml:"id"`
	Name     string  `yaml:"name"`
	APIKey   string  `yaml:"api_key"`
	RPS      float64 `yaml:"rps"`
	Burst    int     `yaml:"burst"`
	DailyCap int     `yaml:"daily_cap"`
}

type seedFile struct {
	Tenants []tenantSeed `yaml:"tenants"`
}

// validate catches problems in the seed file before anything is written.
// Seeding is idempotent and often re-run; without a uniqueness check, a duplicate
// api_key would silently fail to register for a later tenant (INSERT ... ON CONFLICT DO NOTHING),
// showing up as "import succeeded but requests return 401", which is costly to debug.
func (s seedFile) validate() error {
	if len(s.Tenants) == 0 {
		return fmt.Errorf("seed file contains no tenants")
	}

	seenIDs := make(map[string]bool, len(s.Tenants))
	seenKeys := make(map[string]bool, len(s.Tenants))
	for i, t := range s.Tenants {
		if t.ID == "" {
			return fmt.Errorf("tenant #%d is missing id", i+1)
		}
		if t.APIKey == "" {
			return fmt.Errorf("tenant %s is missing api_key", t.ID)
		}
		if seenIDs[t.ID] {
			return fmt.Errorf("duplicate tenant id: %s", t.ID)
		}
		if seenKeys[t.APIKey] {
			return fmt.Errorf("duplicate api_key (belongs to tenant %s)", t.ID)
		}
		seenIDs[t.ID] = true
		seenKeys[t.APIKey] = true

		if t.RPS <= 0 {
			return fmt.Errorf("tenant %s: rps must be greater than 0", t.ID)
		}
		if t.Burst <= 0 {
			return fmt.Errorf("tenant %s: burst must be greater than 0", t.ID)
		}
		if t.DailyCap < 0 {
			return fmt.Errorf("tenant %s: daily_cap must not be negative", t.ID)
		}
	}
	return nil
}

func main() {
	configPath := flag.String("config", "config/config.yaml", "path to the gateway runtime config file (used for database connection settings)")
	seedPath := flag.String("seed", "seed/tenants.yaml", "path to the seed data file")
	flag.Parse()

	// Uses the same config loading path as main.go: load .env first, then expand ${VAR}
	// placeholders, so the database password need not appear in the config file.
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	seedData, err := os.ReadFile(*seedPath)
	if err != nil {
		log.Fatalf("failed to read seed file: %v", err)
	}
	var seed seedFile
	if err := yaml.Unmarshal(seedData, &seed); err != nil {
		log.Fatalf("failed to parse seed file: %v", err)
	}
	if err := seed.validate(); err != nil {
		log.Fatalf("seed data validation failed: %v", err)
	}

	ctx := context.Background()
	start := time.Now()

	pgPool, err := pgstore.NewPool(cfg.Postgres.DSN())
	if err != nil {
		log.Fatalf("failed to connect to PostgreSQL: %v", err)
	}
	defer pgPool.Close()

	// The seed tool also connects to Redis: after creating or updating a tenant that was
	// previously cached (e.g. repeatedly tuning a tenant's rps in a test environment),
	// the gateway would keep using the stale cached value for up to 5 minutes until
	// the cache expires, so the seed tool invalidates that cache proactively.
	redisClient, err := redisclient.FromSettings(
		cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB,
		cfg.Redis.DialTimeoutMs, cfg.Redis.ReadTimeoutMs, cfg.Redis.WriteTimeoutMs,
		cfg.Redis.PoolSize,
	)
	if err != nil {
		log.Fatalf("failed to connect to Redis: %v", err)
	}
	defer redisClient.Close()

	store := pgstore.NewTenantStore(pgPool, redisClient)

	for _, t := range seed.Tenants {
		if err := store.CreateTenant(ctx, pgstore.CreateTenantInput{
			ID: t.ID, Name: t.Name, RPS: t.RPS, Burst: t.Burst, DailyCap: t.DailyCap,
		}); err != nil {
			log.Fatalf("failed to create tenant %s: %v", t.ID, err)
		}

		if err := store.RegisterAPIKey(ctx, t.ID, t.APIKey, "seed-import"); err != nil {
			log.Fatalf("failed to register API key for tenant %s: %v", t.ID, err)
		}

		// Invalidate the cache so the imported values take effect immediately.
		if err := store.InvalidateCache(ctx, t.APIKey); err != nil {
			fmt.Printf("[WARN] failed to invalidate cache for tenant %s (import unaffected): %v\n", t.ID, err)
		}

		fmt.Printf("✓ imported tenant %s (%s) rps=%g burst=%d daily_cap=%d\n", t.ID, t.Name, t.RPS, t.Burst, t.DailyCap)
	}

	fmt.Printf("seed import complete: %d tenants (took %s)\n", len(seed.Tenants), time.Since(start).Round(time.Millisecond))
}
