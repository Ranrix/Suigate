// billing: rolls sui_usage_logs up into sui_usage_daily and can print monthly invoices.
//
//	go run ./cmd/billing -config config/config.yaml rollup -day 2026-12-08
//	go run ./cmd/billing -config config/config.yaml invoice -month 2026-12
//
// rollup is idempotent (ON CONFLICT DO UPDATE): re-running the same day yields the same result, suitable for a k8s CronJob.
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
)

const rollupSQL = `
INSERT INTO sui_usage_daily (tenant_id, day, model, requests, input_tokens, output_tokens, cost_micro)
SELECT tenant_id, $3::date, model, count(*), sum(input_tokens), sum(output_tokens), sum(cost_micro)
FROM sui_usage_logs
WHERE billable AND created_at >= $1 AND created_at < $2
GROUP BY tenant_id, model
ON CONFLICT (tenant_id, day, model) DO UPDATE SET
  requests = EXCLUDED.requests, input_tokens = EXCLUDED.input_tokens,
  output_tokens = EXCLUDED.output_tokens, cost_micro = EXCLUDED.cost_micro`

const invoiceSQL = `
SELECT COALESCE(tenant_id,'(total)'), COALESCE(model,'(subtotal)'),
       sum(requests), sum(input_tokens), sum(output_tokens), sum(cost_micro)
FROM sui_usage_daily
WHERE day >= $1 AND day < $2
GROUP BY ROLLUP (tenant_id, model)
ORDER BY 1, 2`

func main() {
	cfgPath := flag.String("config", "config/config.yaml", "path to config file")
	tz := flag.String("tz", "UTC", "time zone for billing days (must match the quota WithQuotaLocation)")
	flag.Parse()
	if flag.NArg() < 1 {
		usage()
	}

	loc, err := time.LoadLocation(*tz)
	if err != nil {
		log.Fatalf("failed to load time zone: %v", err)
	}
	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}
	pool, err := pgstore.NewPool(cfg.Postgres.DSN())
	if err != nil {
		log.Fatalf("failed to connect to PostgreSQL: %v", err)
	}
	defer pool.Close()
	ctx := context.Background()

	sub := flag.NewFlagSet(flag.Arg(0), flag.ExitOnError)
	switch flag.Arg(0) {
	case "rollup":
		dayStr := sub.String("day", time.Now().In(loc).AddDate(0, 0, -1).Format("2006-01-02"), "day to roll up (default: yesterday)")
		_ = sub.Parse(flag.Args()[1:])
		day, err := time.ParseInLocation("2006-01-02", *dayStr, loc)
		if err != nil {
			log.Fatalf("invalid date format: %v", err)
		}
		tag, err := pool.Exec(ctx, rollupSQL, day, day.AddDate(0, 0, 1), *dayStr)
		if err != nil {
			log.Fatalf("rollup failed: %v", err)
		}
		fmt.Printf("✓ %s rollup complete, %d rows written\n", *dayStr, tag.RowsAffected())

	case "invoice":
		monthStr := sub.String("month", time.Now().In(loc).Format("2006-01"), "invoice month YYYY-MM")
		_ = sub.Parse(flag.Args()[1:])
		m, err := time.ParseInLocation("2006-01", *monthStr, loc)
		if err != nil {
			log.Fatalf("invalid month format: %v", err)
		}
		rows, err := pool.Query(ctx, invoiceSQL, m.Format("2006-01-02"), m.AddDate(0, 1, 0).Format("2006-01-02"))
		if err != nil {
			log.Fatalf("failed to query invoice: %v", err)
		}
		defer rows.Close()
		fmt.Printf("%-14s %-12s %10s %14s %14s %12s\n", "tenant", "model", "requests", "input_tokens", "output_tokens", "amount")
		for rows.Next() {
			var tenant, model string
			var req, in, out, cost int64
			if err := rows.Scan(&tenant, &model, &req, &in, &out, &cost); err != nil {
				log.Fatal(err)
			}
			fmt.Printf("%-14s %-12s %10d %14d %14d %12.4f\n", tenant, model, req, in, out, float64(cost)/1e6)
		}
		if err := rows.Err(); err != nil {
			log.Fatal(err)
		}
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: billing [-config path] [-tz zone] rollup [-day YYYY-MM-DD] | invoice [-month YYYY-MM]")
	os.Exit(2)
}
