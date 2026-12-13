// Multi-model routing middleware.
//
// The request body is an io.Reader and can only be read once. After reading it
// to parse the model field, the body must be restored; otherwise the
// ReverseProxy would forward an empty body downstream.
package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"gateway/internal/router"
	"gateway/internal/usage"

	"github.com/gin-gonic/gin"
)

func RoutingMiddleware(rt *router.Router, maxBodyBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		// http.MaxBytesReader caps the read size so a malicious oversized body
		// cannot exhaust gateway memory. This is a required safeguard when
		// reading the entire body into memory.
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)

		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge, gin.H{
				"error": "request body too large or unreadable",
			})
			return
		}
		// Restore the body immediately with a new reader; the ReverseProxy
		// needs to read the full body again to forward it.
		c.Request.Body = io.NopCloser(bytes.NewReader(body))

		var probe struct {
			Model string `json:"model"`
		}
		if err := json.Unmarshal(body, &probe); err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"error": "invalid json body",
			})
			return
		}
		if probe.Model == "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"error": "missing 'model' field in request body",
			})
			return
		}

		// For streaming requests on OpenAI-compatible endpoints, set
		// stream_options.include_usage=true; otherwise vLLM does not return
		// usage in the stream and token billing is impossible.
		if usage.IsOpenAIPath(c.Request.URL.Path) {
			if rewritten, changed := usage.EnsureStreamUsage(body); changed {
				body = rewritten
				c.Request.Body = io.NopCloser(bytes.NewReader(body))
				c.Request.ContentLength = int64(len(body)) // must stay in sync, or upstream truncates/waits on the old length
				c.Request.Header.Set("Content-Length", strconv.Itoa(len(body)))
			}
		}

		route, ok := rt.Resolve(probe.Model)
		if !ok {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"error": "unknown model: " + probe.Model,
			})
			return
		}

		c.Set(BackendContextKey, route.Backend)
		c.Set(ModelContextKey, probe.Model) // used by UsageMiddleware for pricing
		c.Next()
	}
}
