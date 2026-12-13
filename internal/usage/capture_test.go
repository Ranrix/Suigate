package usage

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func newCW(contentType string) *CaptureWriter {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	if contentType != "" {
		c.Writer.Header().Set("Content-Type", contentType)
	}
	return NewCaptureWriter(c.Writer)
}

func write(w *CaptureWriter, parts ...string) TokenCounts {
	for _, p := range parts {
		_, _ = w.Write([]byte(p))
	}
	return w.Finish()
}

// ---------- Ollama native ----------

func TestOllamaNonStream(t *testing.T) {
	w := newCW("application/json")
	got := write(w, `{"model":"qwen2.5","response":"hi","done":true,"prompt_eval_count":12,"eval_count":34}`)
	if got != (TokenCounts{12, 34}) || !w.Found() {
		t.Fatalf("got %+v found=%v", got, w.Found())
	}
}

func TestOllamaStreamSplitAcrossWrites(t *testing.T) {
	w := newCW("application/x-ndjson")
	got := write(w,
		`{"response":"a","done":false}`+"\n",
		`{"response":"b","done":false}`+"\n"+`{"done":true,"prompt_e`,
		`val_count":5,"eval_count":7}`+"\n",
	)
	if got != (TokenCounts{5, 7}) {
		t.Fatalf("got %+v", got)
	}
}

// ---------- OpenAI / vLLM ----------

func TestOpenAINonStreamPrettyPrinted(t *testing.T) {
	w := newCW("application/json")
	// Multi-line pretty-printed JSON: line-based parsing would fail, so it must be parsed as a whole
	got := write(w, "{\n  \"id\": \"cmpl-1\",\n  \"choices\": [],\n",
		"  \"usage\": {\n    \"prompt_tokens\": 20,\n    \"completion_tokens\": 80,\n    \"total_tokens\": 100\n  }\n}\n")
	if got != (TokenCounts{20, 80}) {
		t.Fatalf("got %+v", got)
	}
}

func TestOpenAISSEWithIncludeUsage(t *testing.T) {
	w := newCW("text/event-stream; charset=utf-8")
	got := write(w,
		"data: {\"choices\":[{\"delta\":{\"content\":\"he\"}}],\"usage\":null}\n\n",
		"data: {\"choices\":[{\"delta\":{\"content\":\"llo\"}}],\"usage\":null}\n\n",
		"data: {\"choices\":[],\"usage\":{\"prompt_tokens\":9,\"compl",
		"etion_tokens\":3,\"total_tokens\":12}}\n\n",
		"data: [DONE]\n\n",
	)
	if got != (TokenCounts{9, 3}) || !w.Found() {
		t.Fatalf("got %+v found=%v", got, w.Found())
	}
}

func TestVLLMContinuousUsageTakesLast(t *testing.T) {
	w := newCW("text/event-stream")
	got := write(w,
		"data: {\"choices\":[{\"delta\":{\"content\":\"a\"}}],\"usage\":{\"prompt_tokens\":9,\"completion_tokens\":1}}\n\n",
		"data: {\"choices\":[{\"delta\":{\"content\":\"b\"}}],\"usage\":{\"prompt_tokens\":9,\"completion_tokens\":2}}\n\n",
		"data: [DONE]\n\n",
	)
	if got != (TokenCounts{9, 2}) {
		t.Fatalf("got %+v", got)
	}
}

func TestSSEWithoutUsageIsNotFound(t *testing.T) {
	w := newCW("text/event-stream")
	got := write(w, "data: {\"choices\":[{\"delta\":{\"content\":\"x\"}}]}\n\n", "data: [DONE]\n\n")
	if got != (TokenCounts{}) || w.Found() {
		t.Fatalf("expected 0 and Found()=false when usage is absent, got %+v found=%v", got, w.Found())
	}
}

func TestErrorBody(t *testing.T) {
	w := newCW("application/json")
	if got := write(w, `{"error":"boom"}`); got != (TokenCounts{}) || w.Found() {
		t.Fatalf("got %+v", got)
	}
}

// ---------- Pricing ----------

func TestPriceCost(t *testing.T) {
	p := Price{InputMicro: 2_000_000, OutputMicro: 6_000_000}
	if got := p.Cost(TokenCounts{1000, 500}); got != 5000 {
		t.Fatalf("got %d", got)
	}
}

// ---------- Request rewriting ----------

func TestEnsureStreamUsage(t *testing.T) {
	cases := []struct {
		name, in string
		changed  bool
	}{
		{"stream without options", `{"model":"m","stream":true,"messages":[]}`, true},
		{"preserve other options", `{"model":"m","stream":true,"stream_options":{"foo":1}}`, true},
		{"non-stream unchanged", `{"model":"m","stream":false}`, false},
		{"missing stream unchanged", `{"model":"m"}`, false},
		{"explicit caller false respected", `{"stream":true,"stream_options":{"include_usage":false}}`, false},
		{"already true unchanged", `{"stream":true,"stream_options":{"include_usage":true}}`, false},
		{"non-JSON unchanged", `not json`, false},
	}
	for _, c := range cases {
		out, changed := EnsureStreamUsage([]byte(c.in))
		if changed != c.changed {
			t.Errorf("%s: changed=%v, want %v", c.name, changed, c.changed)
			continue
		}
		if !changed {
			if string(out) != c.in {
				t.Errorf("%s: body must be returned unchanged when not rewritten", c.name)
			}
			continue
		}
		var v struct {
			Model         string         `json:"model"`
			StreamOptions map[string]any `json:"stream_options"`
		}
		if err := json.Unmarshal(out, &v); err != nil || v.StreamOptions["include_usage"] != true {
			t.Errorf("%s: unexpected rewrite result: %s", c.name, out)
		}
		if c.name == "preserve other options" && v.StreamOptions["foo"] != float64(1) {
			t.Errorf("existing stream_options fields were lost: %s", out)
		}
	}
}
