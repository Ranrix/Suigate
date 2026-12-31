// AI gateway: a unified proxy in front of multiple model backends, providing
// authentication, rate limiting, quotas, multi-model routing, and streaming forwarding.
//
// Run with: go run .          (the whole package, not main.go: the engine is assembled in engine.go)
// Reads config/config.yaml by default; use -config to specify another path.
// ${VAR} placeholders in the config are resolved from .env or environment variables; see internal/config/env.go.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"gateway/internal/config"
	"gateway/internal/health"
	"gateway/internal/logger"
	"gateway/internal/metrics"
	"gateway/internal/modelregistry"
	"gateway/internal/pgstore"
	"gateway/internal/proxy"
	"gateway/internal/ratelimit"
	"gateway/internal/redisclient"
	"gateway/internal/router"
	"gateway/internal/usage"
)

func main() {
	configPath := flag.String("config", "config/config.yaml", "path to config file")
	flag.Parse()

	// ---------- 1. Load configuration ----------
	cfg, err := config.Load(*configPath)
	if err != nil {
		// The logger is not set up yet (its level/format come from the config),
		// so early startup errors go to stderr via the standard library.
		log.Fatalf("failed to load config: %v", err)
	}

	// ---------- 2. Initialize the logger ----------
	// Done first so every subsequent initialization step can be logged;
	// the log level/format come from the config and .env, so it must follow config loading.
	appLogger, err := logger.New(cfg.Log)
	if err != nil {
		log.Fatalf("failed to initialize logger: %v", err)
	}
	slog.SetDefault(appLogger) // route all slog.Default() fallbacks (including logger.FromContext) here

	appLogger.Info("config loaded",
		"config", *configPath,
		"port", cfg.Server.Port,
		"log_level", cfg.Log.Level,
		"log_format", cfg.Log.Format,
	)

	// ---------- 3. Initialize components ----------

	// Initialize the Redis client. It pings once on creation, so a connection failure
	// aborts at startup instead of surfacing only when production traffic arrives.
	// Parameter mapping lives in redisclient.FromSettings so cmd/seed and the gateway
	// share the same timeout/pool settings.
	redisClient, err := redisclient.FromSettings(
		cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB,
		cfg.Redis.DialTimeoutMs, cfg.Redis.ReadTimeoutMs, cfg.Redis.WriteTimeoutMs,
		cfg.Redis.PoolSize,
	)
	if err != nil {
		fatal(appLogger, "failed to initialize Redis", err)
	}
	defer redisClient.Close() // release pool resources before exit

	// Initialize the PostgreSQL pool, likewise verifying the connection at startup.
	// pgstore.NewPool takes a single DSN string built by cfg.Postgres.DSN(), so main.go
	// does not need to know the DSN format; that detail is encapsulated in the config package.
	pgPool, err := pgstore.NewPool(cfg.Postgres.DSN())
	if err != nil {
		fatal(appLogger, "failed to initialize PostgreSQL", err)
	}
	defer pgPool.Close()

	// Tenant store: combines the PostgreSQL pool and Redis client, implementing
	// "check cache, fall back to the database on miss, then populate the cache".
	// Tenants are not registered from config.yaml; they are written to PostgreSQL
	// beforehand by the cmd/seed tool.
	tenantStore := pgstore.NewTenantStore(pgPool, redisClient)

	modelRouter := router.NewRouter()
	if cfg.ModelRegistry.Enabled {
		interval := time.Duration(cfg.ModelRegistry.RefreshIntervalSeconds) * time.Second
		registryDSN := cfg.ModelRegistry.DSN
		if strings.TrimSpace(registryDSN) == "" {
			registryDSN = cfg.Postgres.DSN()
		}
		registryCtx, registryCancel := context.WithCancel(context.Background())
		defer registryCancel()
		registryConnectCtx, registryConnectCancel := context.WithTimeout(context.Background(), 5*time.Second)
		registry, err := modelregistry.New(registryConnectCtx, registryDSN, modelRouter, interval)
		registryConnectCancel()
		if err != nil {
			fatal(appLogger, "failed to initialize model registry", err)
		}
		defer registry.Close()
		refreshCtx, refreshCancel := context.WithTimeout(context.Background(), 5*time.Second)
		count, _, err := registry.Refresh(refreshCtx)
		refreshCancel()
		if err != nil {
			fatal(appLogger, "failed to load model routes from Admin database", err)
		}
		appLogger.Info("model routes loaded from Admin registry", "count", count)
		go registry.Run(registryCtx)
	} else {
		for _, m := range cfg.Models {
			modelRouter.Register(m.Name, m.Backend)
		}
	}

	// Metrics registry (/metrics endpoint for Prometheus scraping)
	appMetrics := metrics.New()

	pricer, err := usage.NewPGPricer(context.Background(), pgPool, time.Minute)
	if err != nil {
		fatal(appLogger, "failed to load model prices (was 0002_usage_billing.sql applied?)", err)
	}
	defer pricer.Close()

	usageRecorder, err := usage.NewRecorder(pgPool, cfg.Usage.SpoolPath,
		usage.WithHooks(appMetrics.IncUsageDropped, appMetrics.AddUsageFailed))
	if err != nil {
		fatal(appLogger, "failed to initialize durable usage spool", err)
	}

	secs := func(n int) time.Duration { return time.Duration(n) * time.Second }
	secsOr := func(n, def int) time.Duration {
		if n <= 0 {
			n = def
		}
		return secs(n)
	}

	// Rate limiting and quota share one Redis client, separated by key prefixes
	// (ratelimit:xxx and quota:xxx).
	// Degradation when Redis fails: both fall back to per-replica in-memory limits of 1/N
	// rather than allowing unlimited traffic. Each fallback is counted in metrics; logs are
	// sampled every 10 seconds to avoid flooding during an outage.
	var lastFallbackLog atomic.Int64
	onFallback := func(component string) ratelimit.FallbackNotify {
		return func(tenantID string, err error) {
			appMetrics.IncRedisFallback(component)
			now := time.Now().UnixNano()
			last := lastFallbackLog.Load()
			if now-last >= int64(10*time.Second) && lastFallbackLog.CompareAndSwap(last, now) {
				appLogger.Warn("Redis unavailable, falling back to local rate limiting/quota",
					"component", component, "tenant", tenantID, "err", err)
			}
		}
	}
	replicas := cfg.Server.ExpectedReplicas
	rateLimiter := ratelimit.NewFallbackLimiter(ratelimit.NewRedisLimiter(redisClient), replicas, onFallback("ratelimit"))
	quotaTracker := ratelimit.NewFallbackQuota(ratelimit.NewRedisQuotaTracker(redisClient), replicas, onFallback("quota"))

	proxyPool := proxy.NewPool(
		proxy.WithTransport(proxy.NewTransport(proxy.TransportConfig{
			DialTimeout:           time.Duration(cfg.Upstream.DialTimeoutMs) * time.Millisecond,
			ResponseHeaderTimeout: secs(cfg.Upstream.ResponseHeaderTimeoutSeconds),
			IdleConnTimeout:       secs(cfg.Upstream.IdleConnTimeoutSeconds),
			MaxIdleConnsPerHost:   cfg.Upstream.MaxIdleConnsPerHost,
			MaxConnsPerHost:       cfg.Upstream.MaxConnsPerHost,
		})),
		proxy.WithBodyIdleTimeout(secs(cfg.Upstream.StreamIdleTimeoutSeconds)),
	)

	drainer := &health.Drainer{}

	// Readiness probe checks.
	// 2s timeout: when a dependency hangs, the probe must fail promptly rather than hang too.
	// 1s cache: K8s probes may hit frequently; avoid a real ping on every call.
	// Only critical dependencies are checked; model backends are excluded, since a model
	// service outage only affects requests for that model and should not remove the whole
	// gateway instance from the load balancer.
	prober := health.NewProber(2*time.Second, time.Second,
		health.Check{
			Name: "redis",
			Fn:   func(ctx context.Context) error { return redisClient.Ping(ctx).Err() },
		},
		health.Check{
			Name: "postgres",
			Fn:   func(ctx context.Context) error { return pgPool.Ping(ctx) },
		},
	)

	// ---------- 4. Assemble the Gin engine and middleware chain ----------
	// Routes and middleware order live in buildEngine (engine.go) so this
	// order-sensitive logic can be covered directly by unit tests.
	r := buildEngine(engineDeps{
		tenantStore:    tenantStore,
		rateLimiter:    rateLimiter,
		quotaTracker:   quotaTracker,
		modelRouter:    modelRouter,
		proxyPool:      proxyPool,
		metrics:        appMetrics,
		prober:         prober,
		maxBodyBytes:   cfg.Server.MaxBodyBytes,
		trustedProxies: cfg.Server.TrustedProxies,

		drainer:         drainer,
		streamWriteIdle: secsOr(cfg.Server.StreamWriteTimeoutSeconds, 30),
		maxStream:       secsOr(cfg.Server.MaxStreamSeconds, 900),

		usageSink: usageRecorder,
		pricer:    pricer,
	})

	// ---------- 5. Start the HTTP server with graceful shutdown ----------
	// Rather than a plain r.Run(): on a stop signal (e.g. SIGTERM during a K8s rolling
	// update), the server should stop taking new requests but let in-flight ones
	// (especially long streaming responses) finish, instead of killing the process
	// and cutting user requests off mid-stream.
	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second, // slowloris protection: headers must arrive within 10s
		ReadTimeout:       secs(cfg.Server.ReadTimeoutSeconds),
		WriteTimeout:      secs(cfg.Server.WriteTimeoutSeconds), // 0 = disabled; DeadlineWriter takes over
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		appLogger.Info("gateway started", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fatal(appLogger, "server failed to start", err)
		}
	}()

	// Listen for Ctrl+C (SIGINT) or kill (SIGTERM) to trigger graceful shutdown.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	grace := secs(cfg.Server.ShutdownGraceSeconds)
	if cfg.Server.ShutdownGraceSeconds <= 0 {
		grace = secsOr(cfg.Server.MaxStreamSeconds, 900) + 30*time.Second
	}
	if err := gracefulShutdown(srv, drainer, secsOr(cfg.Server.DrainSeconds, 5), grace, appLogger); err != nil {
		usageCloseCtx, usageCloseCancel := context.WithTimeout(context.Background(), 5*time.Second)
		_ = usageRecorder.CloseContext(usageCloseCtx) // pending rows remain in the spool if PostgreSQL is unavailable
		usageCloseCancel()
		fatal(appLogger, "graceful shutdown failed", err)
	}

	usageCloseCtx, usageCloseCancel := context.WithTimeout(context.Background(), 10*time.Second)
	if err := usageRecorder.CloseContext(usageCloseCtx); err != nil {
		appLogger.Warn("usage spool left pending records on disk for next startup", "err", err)
	}
	usageCloseCancel()
	appLogger.Info("gateway shut down cleanly")
}

// fatal logs the error and exits.
//
// os.Exit does not run deferred calls (e.g. defer redisClient.Close()).
// This is intentional for startup failures: the pools are usually empty at that point,
// and the risk of running with a bad config far outweighs leaving a few connections unclosed.
func fatal(logger *slog.Logger, msg string, err error) {
	logger.Error(msg, "err", err)
	os.Exit(1)
}
