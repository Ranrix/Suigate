package usage

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Price is the unit price per 1M tokens, in micro-units.
type Price struct {
	InputMicro  int64
	OutputMicro int64
}

// Cost computes the call cost in micro-units, rounded down.
func (p Price) Cost(t TokenCounts) int64 {
	return (int64(t.Input)*p.InputMicro + int64(t.Output)*p.OutputMicro) / 1_000_000
}

// Pricer returns the currently effective price for a model.
type Pricer interface {
	Price(model string) (Price, bool)
}

// PGPricer reads effective prices from sui_model_prices, caches the whole table in memory,
// and refreshes it periodically in the background. On refresh failure it keeps the previous
// prices (requests do not fail) and only logs the error.
type PGPricer struct {
	pool     *pgxpool.Pool
	mu       sync.RWMutex
	prices   map[string]Price
	stop     chan struct{}
	stopOnce sync.Once
}

func NewPGPricer(ctx context.Context, pool *pgxpool.Pool, refresh time.Duration) (*PGPricer, error) {
	p := &PGPricer{pool: pool, prices: map[string]Price{}, stop: make(chan struct{})}
	if err := p.reload(ctx); err != nil {
		return nil, err // fail fast at startup, consistent with the validate-on-startup approach
	}
	if refresh <= 0 {
		refresh = time.Minute
	}
	go func() {
		t := time.NewTicker(refresh)
		defer t.Stop()
		for {
			select {
			case <-t.C:
				c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				if err := p.reload(c); err != nil {
					slog.Warn("failed to refresh model prices, keeping previous prices", "err", err)
				}
				cancel()
			case <-p.stop:
				return
			}
		}
	}()
	return p, nil
}

const priceSQL = `SELECT DISTINCT ON (model) model, input_price_micro, output_price_micro
	FROM sui_model_prices
	WHERE effective_from <= now()
	ORDER BY model, effective_from DESC`

func (p *PGPricer) reload(ctx context.Context) error {
	rows, err := p.pool.Query(ctx, priceSQL)
	if err != nil {
		return err
	}
	defer rows.Close()
	next := map[string]Price{}
	for rows.Next() {
		var m string
		var pr Price
		if err := rows.Scan(&m, &pr.InputMicro, &pr.OutputMicro); err != nil {
			return err
		}
		next[m] = pr
	}
	if err := rows.Err(); err != nil {
		return err
	}
	p.mu.Lock()
	p.prices = next
	p.mu.Unlock()
	return nil
}

func (p *PGPricer) Price(model string) (Price, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	pr, ok := p.prices[model]
	return pr, ok
}

func (p *PGPricer) Close() { p.stopOnce.Do(func() { close(p.stop) }) }

// StaticPricer is a fixed price table for tests or setups without a database.
type StaticPricer map[string]Price

func (s StaticPricer) Price(model string) (Price, bool) {
	pr, ok := s[model]
	return pr, ok
}
