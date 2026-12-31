package usage

import (
	"encoding/json"
	"strings"
)

// IsOpenAIPath reports whether the path is an OpenAI-compatible generation endpoint
// (used by vLLM and Ollama's /v1 compatibility layer).
func IsOpenAIPath(path string) bool {
	return strings.HasSuffix(path, "/chat/completions") || strings.HasSuffix(path, "/completions")
}

// EnsureStreamUsage adds stream_options.include_usage=true to OpenAI-format streaming requests.
//
// Rationale: OpenAI/vLLM streaming responses omit usage by default, so without this
// parameter token counts would be 0.
// Rules:
//   - not JSON, or stream is not true: return unchanged;
//   - caller explicitly set include_usage (true or false): respect it and return unchanged
//     (an explicit false yields token=0, identifiable in logs via Found()==false);
//   - otherwise: add it, preserving other fields in stream_options.
//
// map[string]json.RawMessage keeps the change minimal: other fields are preserved verbatim
// with no precision loss from decoding.
// Side effect: the client receives an extra final chunk with empty choices containing only
// usage; this is standard OpenAI behavior and mainstream SDKs handle it correctly.
func EnsureStreamUsage(body []byte) ([]byte, bool) {
	var m map[string]json.RawMessage
	if json.Unmarshal(body, &m) != nil {
		return body, false
	}
	var stream bool
	if raw, ok := m["stream"]; !ok || json.Unmarshal(raw, &stream) != nil || !stream {
		return body, false
	}

	opts := map[string]json.RawMessage{}
	if raw, ok := m["stream_options"]; ok && string(raw) != "null" {
		if json.Unmarshal(raw, &opts) != nil {
			return body, false // malformed; leave untouched and let upstream report the error
		}
	}
	if _, ok := opts["include_usage"]; ok {
		return body, false
	}
	opts["include_usage"] = json.RawMessage("true")

	rawOpts, err := json.Marshal(opts)
	if err != nil {
		return body, false
	}
	m["stream_options"] = rawOpts
	out, err := json.Marshal(m)
	if err != nil {
		return body, false
	}
	return out, true
}

// StreamIncludesUsage reports whether a streaming OpenAI request explicitly asks
// the upstream to include usage in its final stream chunk.
func StreamIncludesUsage(body []byte) bool {
	var m struct {
		Stream        bool `json:"stream"`
		StreamOptions struct {
			IncludeUsage bool `json:"include_usage"`
		} `json:"stream_options"`
	}
	return json.Unmarshal(body, &m) == nil && m.Stream && m.StreamOptions.IncludeUsage
}
