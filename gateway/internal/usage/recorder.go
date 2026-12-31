package usage

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Record is a single usage entry.
type Record struct {
	RequestID    string    `json:"request_id"`
	TenantID     string    `json:"tenant_id"`
	APIKeyHash   string    `json:"api_key_hash"`
	Model        string    `json:"model"`
	MappingID    string    `json:"mapping_id"`
	Path         string    `json:"path"`
	ErrorMessage string    `json:"error_message"`
	Status       int       `json:"status"`
	Billable     bool      `json:"billable"`
	InputTokens  int       `json:"input_tokens"`
	OutputTokens int       `json:"output_tokens"`
	CostMicro    int64     `json:"cost_micro"`
	LatencyMs    int       `json:"latency_ms"`
	CreatedAt    time.Time `json:"created_at"`
}

// Sink is the interface the middleware depends on (tests use a fake, no PostgreSQL needed).
type Sink interface {
	Record(Record)
}

// Recorder appends each usage record to a local durable spool before returning,
// then writes records to PostgreSQL in idempotent batches. Records remain in the
// spool across process restarts until PostgreSQL confirms the batch.
type Recorder struct {
	pool       *pgxpool.Pool
	spoolPath  string
	spoolFile  *os.File
	mu         sync.Mutex
	queue      []Record
	wake       chan struct{}
	stop       chan struct{}
	done       chan struct{}
	closed     bool
	closeOnce  sync.Once
	stopOnce   sync.Once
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

// WithHooks sets callbacks for spool write failures and PostgreSQL write failures.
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

func NewRecorder(pool *pgxpool.Pool, spoolPath string, opts ...RecorderOption) (*Recorder, error) {
	if spoolPath == "" {
		spoolPath = filepath.Join("data", "usage-spool.jsonl")
	}
	if err := os.MkdirAll(filepath.Dir(spoolPath), 0o750); err != nil {
		return nil, fmt.Errorf("create usage spool directory: %w", err)
	}

	r := &Recorder{
		pool:       pool,
		spoolPath:  spoolPath,
		wake:       make(chan struct{}, 1),
		stop:       make(chan struct{}),
		done:       make(chan struct{}),
		batchSize:  500,
		flushEvery: time.Second,
		onDropped:  func() {},
		onFailed:   func(int) {},
	}
	for _, opt := range opts {
		opt(r)
	}
	if err := r.openSpool(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	rows, err := pool.Query(ctx, `SELECT api_key_hash FROM sui_usage_logs LIMIT 0`)
	cancel()
	if err != nil {
		_ = r.spoolFile.Close()
		return nil, fmt.Errorf("usage schema is missing api_key_hash; apply migration 0003_usage_key_and_spool.sql: %w", err)
	}
	rows.Close()
	go r.loop()
	return r, nil
}

func (r *Recorder) openSpool() error {
	file, err := os.OpenFile(r.spoolPath, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o600)
	if err != nil {
		return fmt.Errorf("open usage spool: %w", err)
	}
	r.spoolFile = file

	data, err := os.ReadFile(r.spoolPath)
	if err != nil {
		_ = file.Close()
		return fmt.Errorf("read usage spool: %w", err)
	}
	if len(data) > 0 && data[len(data)-1] != '\n' {
		lastNewline := -1
		for i := len(data) - 1; i >= 0; i-- {
			if data[i] == '\n' {
				lastNewline = i
				break
			}
		}
		data = data[:lastNewline+1]
		if err := os.WriteFile(r.spoolPath, data, 0o600); err != nil {
			_ = file.Close()
			return fmt.Errorf("repair incomplete usage spool record: %w", err)
		}
	}
	scanner := bufio.NewScanner(bytesReader(data))
	for line := 1; scanner.Scan(); line++ {
		var rec Record
		if err := json.Unmarshal(scanner.Bytes(), &rec); err != nil {
			_ = file.Close()
			return fmt.Errorf("decode usage spool line %d: %w", line, err)
		}
		r.queue = append(r.queue, rec)
	}
	if err := scanner.Err(); err != nil {
		_ = file.Close()
		return fmt.Errorf("scan usage spool: %w", err)
	}
	if len(r.queue) > 0 {
		slog.Warn("recovered pending usage records from durable spool", "count", len(r.queue), "spool", r.spoolPath)
		r.signal()
	}
	return nil
}

func bytesReader(data []byte) *bytes.Reader { return bytes.NewReader(data) }

func (r *Recorder) Record(rec Record) {
	line, err := json.Marshal(rec)
	if err != nil {
		r.onDropped()
		slog.Error("failed to encode usage record", "request_id", rec.RequestID, "err", err)
		return
	}
	line = append(line, '\n')

	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed || r.spoolFile == nil {
		r.onDropped()
		return
	}
	offset, err := r.spoolFile.Seek(0, io.SeekEnd)
	if err != nil {
		r.onDropped()
		slog.Error("failed to seek usage spool", "request_id", rec.RequestID, "err", err)
		return
	}
	n, err := r.spoolFile.Write(line)
	if err != nil || n != len(line) {
		_ = r.spoolFile.Truncate(offset)
		_, _ = r.spoolFile.Seek(0, io.SeekEnd)
		r.onDropped()
		slog.Error("failed to append usage record to durable spool", "request_id", rec.RequestID, "err", err)
		return
	}
	r.queue = append(r.queue, rec)
	if err := r.spoolFile.Sync(); err != nil {
		r.onDropped()
		slog.Error("failed to sync usage spool", "request_id", rec.RequestID, "err", err)
	}
	r.signal()
}

func (r *Recorder) signal() {
	select {
	case r.wake <- struct{}{}:
	default:
	}
}

func (r *Recorder) loop() {
	defer close(r.done)
	ticker := time.NewTicker(r.flushEvery)
	defer ticker.Stop()
	backoff := time.Second
	flushDue := false

	for {
		if r.shouldFlush(flushDue) {
			flushDue = false
			batch := r.peekBatch()
			if err := r.flush(batch); err != nil {
				r.onFailed(len(batch))
				slog.Error("usage batch write failed; records retained in durable spool", "count", len(batch), "err", err)
				if !r.waitRetry(backoff) {
					return
				}
				if backoff < 30*time.Second {
					backoff *= 2
					if backoff > 30*time.Second {
						backoff = 30 * time.Second
					}
				}
				continue
			}
			backoff = time.Second
			if err := r.acknowledge(len(batch)); err != nil {
				slog.Error("failed to compact usage spool after database commit; retrying idempotently", "count", len(batch), "err", err)
				if !r.waitRetry(backoff) {
					return
				}
				continue
			}
			continue
		}

		if r.isClosed() {
			return
		}
		select {
		case <-r.wake:
		case <-ticker.C:
			flushDue = true
		case <-r.stop:
			return
		}
	}
}

func (r *Recorder) waitRetry(delay time.Duration) bool {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return true
	case <-r.stop:
		return false
	}
}

func (r *Recorder) shouldFlush(flushDue bool) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.queue) >= r.batchSize || (r.closed && len(r.queue) > 0) || (flushDue && len(r.queue) > 0)
}

func (r *Recorder) peekBatch() []Record {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.queue) == 0 {
		return nil
	}
	n := len(r.queue)
	if n > r.batchSize {
		n = r.batchSize
	}
	batch := make([]Record, n)
	copy(batch, r.queue[:n])
	return batch
}

func (r *Recorder) isClosed() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.closed && len(r.queue) == 0
}

const insertSQL = `INSERT INTO sui_usage_logs
	(request_id, tenant_id, api_key_hash, model, mapping_id, request_path, status, error_message, billable, input_tokens, output_tokens, cost_micro, latency_ms, created_at)
	VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
	ON CONFLICT (request_id) DO NOTHING`

func (r *Recorder) flush(batch []Record) error {
	if len(batch) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	b := &pgx.Batch{}
	for _, x := range batch {
		b.Queue(insertSQL, x.RequestID, x.TenantID, x.APIKeyHash, x.Model, x.MappingID, x.Path, x.Status, x.ErrorMessage, x.Billable,
			x.InputTokens, x.OutputTokens, x.CostMicro, x.LatencyMs, x.CreatedAt)
	}
	return r.pool.SendBatch(ctx, b).Close()
}

func (r *Recorder) acknowledge(count int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if count > len(r.queue) {
		return errors.New("usage spool queue changed unexpectedly")
	}
	remaining := r.queue[count:]
	tempPath := r.spoolPath + ".tmp"
	temp, err := os.OpenFile(tempPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(temp)
	for _, rec := range remaining {
		if err := encoder.Encode(rec); err != nil {
			_ = temp.Close()
			return err
		}
	}
	if err := temp.Sync(); err != nil {
		_ = temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tempPath, r.spoolPath); err != nil {
		return err
	}
	if err := r.spoolFile.Close(); err != nil {
		return err
	}
	r.spoolFile, err = os.OpenFile(r.spoolPath, os.O_RDWR|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	r.queue = append([]Record(nil), remaining...)
	return nil
}

// Close stops accepting records and drains the durable spool. If PostgreSQL is
// unavailable, retries continue and the process remains alive with records safe
// on disk instead of discarding them.
func (r *Recorder) Close() {
	_ = r.CloseContext(context.Background())
}

// CloseContext drains the spool until the context expires. On timeout it stops
// the worker without compacting pending records, leaving them available on disk
// for the next process start.
func (r *Recorder) CloseContext(ctx context.Context) error {
	r.closeOnce.Do(func() {
		r.mu.Lock()
		r.closed = true
		r.mu.Unlock()
		r.signal()
	})
	var closeErr error
	select {
	case <-r.done:
	case <-ctx.Done():
		r.stopOnce.Do(func() { close(r.stop) })
		<-r.done
		closeErr = ctx.Err()
	}
	r.mu.Lock()
	if r.spoolFile != nil {
		_ = r.spoolFile.Close()
		r.spoolFile = nil
	}
	r.mu.Unlock()
	return closeErr
}
