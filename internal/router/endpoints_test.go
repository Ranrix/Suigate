package router

import (
	"net/http"
	"reflect"
	"testing"
)

func TestDefaultEndpointPolicy(t *testing.T) {
	p := DefaultEndpointPolicy()

	cases := []struct {
		name         string
		method, path string
		want         Verdict
		wantAllow    []string
	}{
		{"generate", http.MethodPost, "/api/generate", Allowed, nil},
		{"chat", http.MethodPost, "/api/chat", Allowed, nil},
		{"embed", http.MethodPost, "/api/embed", Allowed, nil},
		{"embeddings", http.MethodPost, "/api/embeddings", Allowed, nil},

		// Ollama admin endpoints: must never be exposed to tenants
		{"pull", http.MethodPost, "/api/pull", NotFound, nil},
		{"push", http.MethodPost, "/api/push", NotFound, nil},
		{"delete", http.MethodDelete, "/api/delete", NotFound, nil},
		{"create", http.MethodPost, "/api/create", NotFound, nil},
		{"copy", http.MethodPost, "/api/copy", NotFound, nil},
		{"tags leaks installed models", http.MethodGet, "/api/tags", NotFound, nil},

		// Path variants: matching must be exact
		{"trailing slash", http.MethodPost, "/api/generate/", NotFound, nil},
		{"path traversal", http.MethodPost, "/api/generate/../pull", NotFound, nil},
		{"case mismatch", http.MethodPost, "/API/generate", NotFound, nil},
		{"empty path", http.MethodPost, "", NotFound, nil},

		// Correct path, wrong method
		{"GET generate", http.MethodGet, "/api/generate", MethodNotAllowed, []string{"POST"}},
		{"DELETE chat", http.MethodDelete, "/api/chat", MethodNotAllowed, []string{"POST"}},
		{"OPTIONS embed", http.MethodOptions, "/api/embed", MethodNotAllowed, []string{"POST"}},

		// OpenAI-compatible paths
		{"v1 chat", http.MethodPost, "/v1/chat/completions", Allowed, nil},
		{"v1 completions", http.MethodPost, "/v1/completions", Allowed, nil},
		{"v1 embeddings", http.MethodPost, "/v1/embeddings", Allowed, nil},
		{"v1 models not exposed", http.MethodGet, "/v1/models", NotFound, nil},
		{"v1 trailing slash", http.MethodPost, "/v1/chat/completions/", NotFound, nil},
		{"v1 case mismatch", http.MethodPost, "/V1/chat/completions", NotFound, nil},
		{"GET v1 chat", http.MethodGet, "/v1/chat/completions", MethodNotAllowed, []string{"POST"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, allow := p.Check(tc.method, tc.path)
			if got != tc.want {
				t.Fatalf("%s %s: want %v, got %v", tc.method, tc.path, tc.want, got)
			}
			if !reflect.DeepEqual(allow, tc.wantAllow) {
				t.Errorf("Allow: want %v, got %v", tc.wantAllow, allow)
			}
		})
	}
}

func TestEndpointPolicyReportsAllMethodsSorted(t *testing.T) {
	p := NewEndpointPolicy(
		Endpoint{http.MethodPost, "/x"},
		Endpoint{http.MethodGet, "/x"},
	)
	verdict, allow := p.Check(http.MethodDelete, "/x")
	if verdict != MethodNotAllowed || !reflect.DeepEqual(allow, []string{"GET", "POST"}) {
		t.Errorf("got (%v, %v)", verdict, allow)
	}
}
