package health

import "sync/atomic"

// Drainer signals that this instance is shutting down and should receive no new traffic.
//
// The first step of graceful shutdown is not srv.Shutdown but making /readyz return 503,
// then starting Shutdown once the load balancer / K8s Endpoints have removed the instance.
// In the reverse order, new requests arriving between SIGTERM and the LB noticing the removal
// would be rejected by Shutdown, and clients would see connection resets.
//
// The zero value is ready to use; Draining() on a nil pointer always returns false, so tests can omit it.
type Drainer struct {
	draining atomic.Bool
}

// Start enters the draining state; it is irreversible.
func (d *Drainer) Start() { d.draining.Store(true) }

// Draining reports whether the instance is draining.
func (d *Drainer) Draining() bool { return d != nil && d.draining.Load() }
