package usage

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Record is a single usage entry.
type Record struct {
	RequestID    string
	TenantID     string
	Model        string
	Status       int
	Billable     bool
	InputTokens  int
	OutputTokens int
	CostMicro    int64
	LatencyMs    int
	CreatedAt    time.Time
}

// Sink is the interface the middleware depends on (tests use a fake, no PostgreSQL needed).
type Sink interface {
	Record(Record)
}

// Recorder writes to PostgreSQL asynchronously in batches:
//   - Record never blocks the request path; when the queue is full the record is dropped
//     and onDropped is invoked (for metrics/alerts);
//   - a background goroutine writes a batch every batchSize records or every flushEvery;
//   - Close drains the remaining queue before returning (call during graceful shutdown).
type Recorder struct {
	pool       *pgxpool.Pool
	ch         chan Record
	done       chan struct{}
	batchSize  int
	flushEvery time.Duration
	onDropped  func()
	onFailed   func(n int)
}

type RecorderOption func(*Recorder)

func WithBatch(size int, every time.Duration) RecorderOption {
	return func(r *Recorder) {
		if size > 0 {
			r.batchSize = size
		}
		if every > 0 {
			r.flushEvery = every
		}
	}
}

// WithHooks sets callbacks for dropped records and write failures, used for metrics.
func WithHooks(onDropped func(), onFailed func(n int)) RecorderOption {
	return func(r *Recorder) {
		if onDropped != nil {
			r.onDropped = onDropped
		}
		if onFailed != nil {
			r.onFailed = onFailed
		}
	}
}

func NewRecorder(pool *pgxpool.Pool, bufSize int, opts ...RecorderOption) *Recorder {
	if bufSize <= 0 {
		bufSize = 10000
	}
	r := &Recorder{
		pool:       pool,
		ch:         make(chan Record, bufSize),
		done:       make(chan struct{}),
		batchSize:  500,
		flushEvery: time.Second,
		onDropped:  func() {},
		onFailed:   func(int) {},
	}
	for _, o := range opts {
		o(r)
	}
	go r.loop()
	return r
}

func (r *Recorder) Record(rec Record) {
	select {
	case r.ch <- rec:
	default:
		r.onDropped()
	}
}

func (r *Recorder) loop() {
	defer close(r.done)
	ticker := time.NewTicker(r.flushEvery)
	defer ticker.Stop()
	batch := make([]Record, 0, r.batchSize)

	for {
		select {
		case rec, ok := <-r.ch:
			if !ok {
				r.flush(batch)
				return
			}
			batch = append(batch, rec)
			if len(batch) >= r.batchSize {
				r.flush(batch)
				batch = batch[:0]
			}
		case <-ticker.C:
			if len(batch) > 0 {
				r.flush(batch)
				batch = batch[:0]
			}
		}
	}
}

const insertSQL = `INSERT INTO sui_usage_logs
	(request_id, tenant_id, model, status, billable, input_tokens, output_tokens, cost_micro, latency_ms, created_at)
	VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
	ON CONFLICT (request_id) DO NOTHING`

func (r *Recorder) flush(batch []Record) {
	if len(batch) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	b := &pgx.Batch{}
	for _, x := range batch {
		b.Queue(insertSQL, x.RequestID, x.TenantID, x.Model, x.Status, x.Billable,
			x.InputTokens, x.OutputTokens, x.CostMicro, x.LatencyMs, x.CreatedAt)
	}
	if err := r.pool.SendBatch(ctx, b).Close(); err != nil {
		r.onFailed(len(batch))
		slog.Error("usage batch write failed; records in this batch were not persisted", "count", len(batch), "err", err)
	}
}

// Close stops accepting records and flushes the remainder. It must be called after the HTTP
// server has fully shut down; otherwise in-flight requests calling Record would send on a
// closed channel and panic.
func (r *Recorder) Close() {
	close(r.ch)
	<-r.done
}
