// Package health implements the readiness probe: it checks whether the gateway's external
// dependencies (Redis / PostgreSQL / model backends) are currently available.
//
// Why it is separate from the liveness probe:
//   - The liveness probe (/healthz) only answers "is the process alive?". It must be very
//     lightweight and never depend on external components; otherwise a Redis blip would make
//     K8s think the container is dead and restart all replicas, turning a dependency failure
//     into a self-inflicted cascading outage.
//   - The readiness probe (/readyz) answers "can this instance take traffic now?". If a
//     dependency is down it should fail so the load balancer removes the instance, but the
//     instance is **not restarted**; it rejoins automatically once the dependency recovers.
package health

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Check is a dependency to be checked. Fn returns nil when healthy.
type Check struct {
	Name string
	Fn   func(ctx context.Context) error
}

// Result is the outcome of a single check, returned to the probe caller as JSON.
type Result struct {
	Name  string `json:"name"`
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

// Prober runs a set of checks sequentially and briefly caches the results.
type Prober struct {
	checks  []Check
	timeout time.Duration // per-check timeout
	ttl     time.Duration // result cache duration (<=0 disables caching)

	// now is injectable so tests can control time without sleeping
	now func() time.Time

	mu       sync.Mutex
	cached   []Result
	cachedOK bool
	expires  time.Time
}

// NewProber creates a prober.
//
// ttl: K8s may run several probes (liveness/readiness/startup) at high frequency, and
// monitoring systems may poll as well. Without caching, every probe pings Redis and the
// database, adding load exactly when dependencies are under stress. Caching for about one
// second absorbs repeated probes without delaying detection of recovery for too long.
func NewProber(timeout, ttl time.Duration, checks ...Check) *Prober {
	return &Prober{
		checks:  checks,
		timeout: timeout,
		ttl:     ttl,
		now:     time.Now,
	}
}

// Run executes all checks and returns each result plus whether all are healthy.
//
// It deliberately does not stop at the first failure: operators most need to know which
// dependencies are down, and reporting all of them at once is much faster to act on.
func (p *Prober) Run(ctx context.Context) ([]Result, bool) {
	if results, ok, hit := p.fromCache(); hit {
		return results, ok
	}

	results := make([]Result, 0, len(p.checks))
	healthy := true

	for _, check := range p.checks {
		// Each check has its own timeout: a stuck Redis should not hang the whole probe.
		// A probe timeout would also be a failure to K8s, but would hide the other dependencies' status.
		checkCtx, cancel := context.WithTimeout(ctx, p.timeout)
		err := check.Fn(checkCtx)
		cancel()

		result := Result{Name: check.Name, OK: err == nil}
		if err != nil {
			result.Error = err.Error()
			healthy = false
		}
		results = append(results, result)
	}

	p.store(results, healthy)
	return results, healthy
}

func (p *Prober) fromCache() ([]Result, bool, bool) {
	if p.ttl <= 0 {
		return nil, false, false
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	if p.cached == nil || p.now().After(p.expires) {
		return nil, false, false
	}
	// Return a copy so callers (or JSON encoding) cannot modify the cached data
	return append([]Result(nil), p.cached...), p.cachedOK, true
}

func (p *Prober) store(results []Result, healthy bool) {
	if p.ttl <= 0 {
		return
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	p.cached = append([]Result(nil), results...)
	p.cachedOK = healthy
	p.expires = p.now().Add(p.ttl)
}

// String summarizes results for logs, making failed checks easy to spot.
func (p *Prober) String(results []Result, healthy bool) string {
	if healthy {
		return fmt.Sprintf("healthy (%d checks)", len(results))
	}
	failed := make([]string, 0, len(results))
	for _, r := range results {
		if !r.OK {
			failed = append(failed, r.Name)
		}
	}
	return fmt.Sprintf("unhealthy, failed: %v", failed)
}
