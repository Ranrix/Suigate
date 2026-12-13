// Package router maintains the model name -> backend address mapping used for multi-model routing.
package router

import "sync"

type ModelRoute struct {
	Backend string
}

// Router is a lookup table from model name to backend address.
// It uses an RWMutex because the routing table is read far more often than it is
// modified at runtime, making a read-write lock a better fit than a plain mutex.
type Router struct {
	mu     sync.RWMutex
	routes map[string]ModelRoute
}

func NewRouter() *Router {
	return &Router{routes: make(map[string]ModelRoute)}
}

func (r *Router) Register(model string, backend string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.routes[model] = ModelRoute{Backend: backend}
}

func (r *Router) Resolve(model string) (ModelRoute, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	route, ok := r.routes[model]
	return route, ok
}
