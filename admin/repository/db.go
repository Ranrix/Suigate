package repository

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"sui-admin/pkg/logsafe"
	"sui-admin/pkg/ratelimit"
	"sui-admin/pkg/setting"
	"time"

	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/mysql"
	_ "github.com/jinzhu/gorm/dialects/postgres"
	"github.com/redis/go-redis/v9"
)

var db *gorm.DB
var rdb *redis.Client
var authRateLimiter *ratelimit.Limiter
var ctx = context.Background()

func init() {
	cfg := setting.Database

	var dsn string
	switch cfg.Type {
	case "mysql":
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Name)
	case "postgres":
		dsn = fmt.Sprintf("host=%s port=%s user=%s dbname=%s password=%s sslmode=%s TimeZone=Asia/Shanghai",
			cfg.Host, cfg.Port, cfg.User, cfg.Name, cfg.Password, cfg.SSLMode)
	default:
		log.Fatalf("unsupported database TYPE: %q (only 'mysql' or 'postgres' supported)", cfg.Type)
	}

	var err error
	db, err = gorm.Open(cfg.Type, dsn)
	if err != nil {
		detail := logsafe.RedactSecrets(err.Error(), cfg.Password)
		log.Fatalf("database connection failed: config=%s type=%s host=%s port=%s dbname=%s sslmode=%s: %s",
			setting.ConfigPath, cfg.Type, cfg.Host, cfg.Port, cfg.Name, cfg.SSLMode, detail)
	}

	gorm.DefaultTableNameHandler = func(db *gorm.DB, defaultTableName string) string {
		return cfg.TablePrefix + defaultTableName
	}

	db.SingularTable(true)
	db.LogMode(setting.DatabaseLog)
	db.DB().SetMaxIdleConns(10)
	db.DB().SetMaxOpenConns(100)
	db.DB().SetConnMaxLifetime(time.Hour)

	if cfg.RedisAddr != "" {
		rdb = redis.NewClient(&redis.Options{
			Addr:         cfg.RedisAddr,
			Password:     cfg.RedisPass,
			DB:           cfg.RedisDB,
			DialTimeout:  2 * time.Second,
			ReadTimeout:  500 * time.Millisecond,
			WriteTimeout: 500 * time.Millisecond,
			MaxRetries:   -1,
		})
	}
	authRateLimiter = ratelimit.New(rdb)
}

func GetDB() *gorm.DB {
	return db
}

// AllowAuthAttempt enforces a fixed-window limit shared across replicas through Redis when available.
func AllowAuthAttempt(ctx context.Context, scope, identity string, limit int, window time.Duration) (bool, time.Duration) {
	sum := sha256.Sum256([]byte(identity))
	return authRateLimiter.Allow(ctx, scope+":"+hex.EncodeToString(sum[:]), limit, window)
}

// InvalidateApiKeyCache removes the gateway's cached tenant record for one key.
func InvalidateApiKeyCache(keyHash string) error {
	if rdb == nil {
		return fmt.Errorf("Redis cache invalidation is not configured")
	}
	return rdb.Del(ctx, "tenant:"+keyHash).Err()
}

// InvalidateTenantCache removes every cached key record for a tenant.
func InvalidateTenantCache(tenantID string) error {
	if rdb == nil {
		return fmt.Errorf("Redis cache invalidation is not configured")
	}
	keys, err := tenantCacheKeys(tenantID)
	if err != nil {
		return err
	}
	if len(keys) == 0 {
		return nil
	}
	return rdb.Del(ctx, keys...).Err()
}

func tenantCacheKeys(tenantID string) ([]string, error) {
	rows, err := db.Table("sui_api_keys").Select("key_hash").Where("tenant_id = ?", tenantID).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	keys := make([]string, 0)
	for rows.Next() {
		var hash string
		if err := rows.Scan(&hash); err != nil {
			return nil, err
		}
		keys = append(keys, "tenant:"+hash)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return keys, nil
}

func DeleteTenantWithCacheInvalidation(tenantID string) error {
	keys, err := tenantCacheKeys(tenantID)
	if err != nil {
		return err
	}
	if len(keys) > 0 && rdb == nil {
		return fmt.Errorf("Redis cache invalidation is not configured")
	}
	if err := DeleteTenant(tenantID); err != nil {
		return err
	}
	if len(keys) == 0 {
		return nil
	}
	return rdb.Del(ctx, keys...).Err()
}

func CloseDB() {
	if rdb != nil {
		_ = rdb.Close()
	}
	defer db.Close()
}
