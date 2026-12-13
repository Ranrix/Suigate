package router

import (
	"net/http"
	"sort"
)

// Endpoint is an exposed "method + exact path" pair.
type Endpoint struct {
	Method string
	Path   string
}

// EndpointPolicy is the allowlist of endpoints the gateway exposes.
//
// Rationale: the gateway uses api.Any("/*path") to forward everything under /api/ to the backend
// unchanged. For Ollama, this would let any tenant with a valid key call /api/pull (pull arbitrary
// images and fill the disk), /api/delete (delete models), /api/create, /api/copy, and /api/push.
// The gateway separates inference endpoints from admin endpoints: only explicitly listed inference
// endpoints are allowed; everything else is rejected.
//
// Matching is exact: no path.Clean and no tolerance for trailing slashes, so /api/generate/ and
// /api/generate/../pull are not allowed. The allowlist check and proxy forwarding use the same
// URL.Path, so there is no ambiguity between the path checked and the path forwarded.
type EndpointPolicy struct {
	methods map[string]map[string]struct{} // path -> set of allowed methods
}

func NewEndpointPolicy(eps ...Endpoint) *EndpointPolicy {
	p := &EndpointPolicy{methods: make(map[string]map[string]struct{}, len(eps))}
	for _, ep := range eps {
		set, ok := p.methods[ep.Path]
		if !ok {
			set = make(map[string]struct{})
			p.methods[ep.Path] = set
		}
		set[ep.Method] = struct{}{}
	}
	return p
}

// DefaultEndpointPolicy exposes only Ollama inference endpoints.
// /api/tags, /api/show, /api/ps, and /api/version are deliberately excluded: they reveal internal
// details such as installed models and GPU memory usage, and these bodyless GET requests cannot pass
// RoutingMiddleware anyway. Add entries here to support OpenAI-compatible paths (/v1/...).
func DefaultEndpointPolicy() *EndpointPolicy {
	return NewEndpointPolicy(
		Endpoint{http.MethodPost, "/api/generate"},
		Endpoint{http.MethodPost, "/api/chat"},
		Endpoint{http.MethodPost, "/api/embed"},
		Endpoint{http.MethodPost, "/api/embeddings"},

		Endpoint{http.MethodPost, "/v1/chat/completions"},
		Endpoint{http.MethodPost, "/v1/completions"},
		Endpoint{http.MethodPost, "/v1/embeddings"},
	)
}

// Verdict is the result of an allowlist check.
type Verdict int

const (
	Allowed          Verdict = iota // allowed
	NotFound                        // path not in allowlist
	MethodNotAllowed                // path allowed, but method is not
)

// Check returns the verdict. For MethodNotAllowed it also returns the sorted list of methods
// allowed for the path, for use in the Allow response header.
func (p *EndpointPolicy) Check(method, path string) (Verdict, []string) {
	set, ok := p.methods[path]
	if !ok {
		return NotFound, nil
	}
	if _, ok := set[method]; ok {
		return Allowed, nil
	}
	allowed := make([]string, 0, len(set))
	for m := range set {
		allowed = append(allowed, m)
	}
	sort.Strings(allowed)
	return MethodNotAllowed, allowed
}
