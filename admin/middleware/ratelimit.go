package middleware

import (
	"math"
	"net/http"
	"strconv"
	"time"

	"sui-admin/repository"

	"github.com/gin-gonic/gin"
)

// RateLimit applies a per-client fixed-window limit backed by Redis with a local fallback.
func RateLimit(scope string, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		allowed, retryAfter := repository.AllowAuthAttempt(c.Request.Context(), scope, c.ClientIP(), limit, window)
		if allowed {
			c.Next()
			return
		}
		seconds := int(math.Ceil(retryAfter.Seconds()))
		if seconds < 1 {
			seconds = 1
		}
		c.Header("Retry-After", strconv.Itoa(seconds))
		c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
			"code": http.StatusTooManyRequests,
			"msg":  "请求过于频繁，请稍后重试",
		})
	}
}
