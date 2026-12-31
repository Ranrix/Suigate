package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"gateway/internal/health"
)

// gracefulShutdown takes the instance offline in three steps:
//
//  1. Enter draining: /readyz immediately returns 503 so the load balancer removes this instance.
//  2. Wait for drain: give the LB / kube-proxy / Endpoints time to propagate the removal.
//     Requests are still served normally during this window (some new requests may still arrive).
//  3. srv.Shutdown: stop accepting new connections and wait up to grace for in-flight requests
//     (especially long streaming responses) to finish. On timeout, remaining connections are
//     force-closed and an error is returned; the caller should exit with a non-zero status.
//
// K8s terminationGracePeriodSeconds must be >= drain + grace; otherwise kubelet
// sends SIGKILL before graceful shutdown completes.
func gracefulShutdown(srv *http.Server, d *health.Drainer, drain, grace time.Duration, log *slog.Logger) error {
	d.Start()
	log.Info("shutdown started: /readyz now returns 503, waiting for load balancer to drain traffic", "drain", drain.String())
	if drain > 0 {
		time.Sleep(drain)
	}

	log.Info("no longer accepting new connections, waiting for in-flight requests to finish", "grace", grace.String())
	ctx, cancel := context.WithTimeout(context.Background(), grace)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		_ = srv.Close() // grace period exhausted with requests still running: force-close to avoid hanging the process
		return fmt.Errorf("graceful shutdown timed out, remaining connections forcibly closed: %w", err)
	}
	return nil
}
