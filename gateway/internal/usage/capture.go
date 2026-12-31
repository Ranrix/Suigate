// Package usage extracts token usage from responses, persists it asynchronously, and handles pricing.
package usage

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// maxBuf caps buffering of a single line or non-streaming response body at 1MB; beyond that,
// parsing is abandoned to bound memory usage.
const maxBuf = 1 << 20

// TokenCounts holds the token counts for a single call.
type TokenCounts struct {
	Input  int
	Output int
}

type captureMode int

const (
	modeUnknown captureMode = iota
	modeLines               // line-based: Ollama NDJSON streams, OpenAI/vLLM SSE streams
	modeWhole               // whole-body: non-streaming JSON (possibly multi-line pretty-printed)
)

// CaptureWriter passes all writes through (the embedded gin.ResponseWriter keeps Flush, so
// streamed chunks still arrive incrementally) while extracting token usage from the response.
// Three formats are supported:
//
//   - Ollama native:      last line {"done":true,"prompt_eval_count":N,"eval_count":M}
//   - OpenAI non-stream:  {"usage":{"prompt_tokens":N,"completion_tokens":M}}
//   - OpenAI/vLLM SSE:    data: {...,"usage":{...}}, terminated by data: [DONE];
//     streams only include usage when the request sets stream_options.include_usage=true,
//     see EnsureStreamUsage.
//
// If usage appears multiple times, the last occurrence wins (vLLM with
// continuous_usage_stats sends cumulative values in every chunk).
type CaptureWriter struct {
	gin.ResponseWriter
	mode          captureMode
	buf           []byte
	overflow      bool
	counts        TokenCounts
	found         bool
}

func NewCaptureWriter(w gin.ResponseWriter) *CaptureWriter {
	return &CaptureWriter{ResponseWriter: w}
}

func (w *CaptureWriter) Write(b []byte) (int, error) {
	n, err := w.ResponseWriter.Write(b)
	if w.mode == modeUnknown {
		w.mode = detectMode(w.Header().Get("Content-Type"))
	}
	if w.mode == modeWhole {
		w.appendBuf(b[:n])
	} else {
		w.scanLines(b[:n])
	}
	return n, err
}

func (w *CaptureWriter) WriteString(s string) (int, error) {
	return w.Write([]byte(s))
}

// detectMode picks the parsing mode from the response Content-Type on the first write
// (headers are final by then). application/json (not ndjson) is a single complete JSON
// document that may span multiple lines and must be parsed as a whole; everything else
// (text/event-stream, application/x-ndjson, unset) is parsed line by line.
func detectMode(ct string) captureMode {
	ct = strings.ToLower(ct)
	if strings.Contains(ct, "json") && !strings.Contains(ct, "ndjson") {
		return modeWhole
	}
	return modeLines
}

func (w *CaptureWriter) scanLines(b []byte) {
	for len(b) > 0 {
		i := bytes.IndexByte(b, '\n')
		if i < 0 {
			w.appendBuf(b)
			return
		}
		w.appendBuf(b[:i])
		w.flushBuf()
		b = b[i+1:]
	}
}

func (w *CaptureWriter) appendBuf(b []byte) {
	if w.overflow {
		return
	}
	if len(w.buf)+len(b) > maxBuf {
		w.overflow = true
		w.buf = w.buf[:0]
		return
	}
	w.buf = append(w.buf, b...)
}

func (w *CaptureWriter) flushBuf() {
	if !w.overflow && len(w.buf) > 0 {
		line := bytes.TrimSpace(w.buf)
		if bytes.HasPrefix(line, []byte("data:")) {
			line = bytes.TrimSpace(line[len("data:"):])
		}
		if c, ok := parseUsage(w.buf); ok {
			w.counts, w.found = c, true
		}
	}
	w.buf = w.buf[:0]
	w.overflow = false
}

// Finish processes any remaining buffer (a whole non-streaming response, or a final line
// without a trailing newline) and returns the token counts.
func (w *CaptureWriter) Finish() TokenCounts {
	w.flushBuf()
	return w.counts
}

// Found reports whether usage was found in the response (false means zero tokens indicates
// "not reported" rather than "actually zero").
func (w *CaptureWriter) Found() bool { return w.found }

type usagePayload struct {
	// Ollama native
	Done            bool `json:"done"`
	PromptEvalCount int  `json:"prompt_eval_count"`
	EvalCount       int  `json:"eval_count"`
	// OpenAI / vLLM; intermediate stream chunks carry "usage": null, so a nil pointer is skipped
	Usage *struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
	} `json:"usage"`
}

// parseUsage parses a single line or a complete JSON document. A fast byte match filters
// first, so most stream chunks (which lack both keys) never reach JSON decoding.
func parseUsage(line []byte) (TokenCounts, bool) {
	line = bytes.TrimSpace(line)
	if bytes.HasPrefix(line, []byte("data:")) { // SSE
		line = bytes.TrimSpace(line[len("data:"):])
	}
	if len(line) == 0 || line[0] != '{' {
		return TokenCounts{}, false // empty lines, [DONE], and SSE fields like event:/id:
	}
	if !bytes.Contains(line, []byte(`"usage"`)) && !bytes.Contains(line, []byte(`"done"`)) {
		return TokenCounts{}, false
	}
	var p usagePayload
	if json.Unmarshal(line, &p) != nil {
		return TokenCounts{}, false
	}
	if p.Usage != nil {
		return TokenCounts{Input: p.Usage.PromptTokens, Output: p.Usage.CompletionTokens}, true
	}
	if p.Done {
		return TokenCounts{Input: p.PromptEvalCount, Output: p.EvalCount}, true
	}
	return TokenCounts{}, false
}

// Unwrap lets http.ResponseController see through this wrapper to the underlying connection
// for SetWriteDeadline and Flush. Without it, the proxy's streaming write-timeout protection
// would not work.
func (w *CaptureWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
