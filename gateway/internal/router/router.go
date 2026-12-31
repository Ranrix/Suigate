// Package router maintains model-to-backend mappings and their local health.
package router

import (
	"math/rand"
	"sync"
	"time"
)

type ModelRoute struct {
	ID            string
	Backend       string
	UpstreamModel string
	PathPrefix    string
	Authorization string
	Priority      int
	Weight        int
}

type routeHealth struct {
	failures  int
	downUntil time.Time
}

type Router struct {
	mu     sync.Mutex
	routes map[string][]ModelRoute
	health map[string]routeHealth
}

func NewRouter() *Router {
	return &Router{routes: make(map[string][]ModelRoute), health: make(map[string]routeHealth)}
}

func (r *Router) Register(model, backend string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.routes[model] = []ModelRoute{{Backend: backend, Weight: 1}}
}

// Replace atomically installs a full routing snapshot and preserves health for unchanged mappings.
func (r *Router) Replace(routes map[string][]ModelRoute) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	changed := len(r.routes) != len(routes)
	if !changed {
		for model, next := range routes {
			current := r.routes[model]
			if len(current) != len(next) {
				changed = true
				break
			}
			for i := range next {
				if current[i] != next[i] {
					changed = true
					break
				}
			}
			if changed {
				break
			}
		}
	}
	if changed {
		health := make(map[string]routeHealth)
		for _, group := range routes {
			for _, route := range group {
				if h, ok := r.health[route.ID]; ok && route.ID != "" {
					health[route.ID] = h
				}
			}
		}
		r.health = health
	}
	next := make(map[string][]ModelRoute, len(routes))
	for model, group := range routes {
		copyGroup := append([]ModelRoute(nil), group...)
		if len(copyGroup) > 1 {
			sortRoutes(copyGroup)
		}
		next[model] = copyGroup
	}
	r.routes = next
	return changed
}

func sortRoutes(routes []ModelRoute) {
	for i := 1; i < len(routes); i++ {
		for j := i; j > 0 && routes[j].Priority < routes[j-1].Priority; j-- {
			routes[j], routes[j-1] = routes[j-1], routes[j]
		}
	}
}

// Resolve chooses a healthy route from the highest priority tier using weighted random selection.
func (r *Router) Resolve(model string) (ModelRoute, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	group, ok := r.routes[model]
	if !ok || len(group) == 0 {
		return ModelRoute{}, false
	}
	now := time.Now()
	var candidates []ModelRoute
	var bestPriority int
	var selectedTier bool
	for _, route := range group {
		if selectedTier && route.Priority != bestPriority {
			break
		}
		if route.Weight <= 0 {
			continue
		}
		if h := r.health[route.ID]; route.ID == "" || h.downUntil.IsZero() || !now.Before(h.downUntil) {
			if !selectedTier {
				bestPriority, selectedTier = route.Priority, true
			}
			if route.Priority == bestPriority {
				candidates = append(candidates, route)
			}
		}
	}
	if len(candidates) == 0 {
		// All routes are cooling down. Probe the one whose cooldown expires first.
		var chosen ModelRoute
		var earliest time.Time
		for _, route := range group {
			h := r.health[route.ID]
			if route.Weight > 0 && (earliest.IsZero() || h.downUntil.Before(earliest)) {
				chosen, earliest = route, h.downUntil
			}
		}
		if chosen.Backend == "" {
			return ModelRoute{}, false
		}
		return chosen, true
	}
	total := 0
	for _, route := range candidates {
		total += route.Weight
	}
	pick := rand.Intn(total)
	for _, route := range candidates {
		if pick < route.Weight {
			return route, true
		}
		pick -= route.Weight
	}
	return candidates[len(candidates)-1], true
}

// Report updates local circuit state. Two upstream failures open the circuit for 20 seconds.
func (r *Router) Report(route ModelRoute, status int) bool {
	if route.ID == "" {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	h := r.health[route.ID]
	if status >= 500 {
		h.failures++
		if h.failures >= 2 {
			h.downUntil = time.Now().Add(20 * time.Second)
		}
	} else if status >= 200 && status < 500 {
		h = routeHealth{}
	}
	r.health[route.ID] = h
	return !h.downUntil.IsZero() && time.Now().Before(h.downUntil)
}
