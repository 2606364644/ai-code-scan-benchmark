package middleware

import (
	"sync"
	"time"

	"crmcontact01/internal/util"

	"github.com/gin-gonic/gin"
)

func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		durationMs := time.Since(start).Milliseconds()
		util.LogRequest(c.Request.Method, c.Request.URL.Path, c.ClientIP(), c.Writer.Status(), durationMs)
	}
}

type rateLimitEntry struct {
	count     int
	windowEnd time.Time
	mu        sync.Mutex
}

var rateLimitStore sync.Map

const (
	rateLimitWindow   = time.Minute
	rateLimitMaxReqs  = 120
)

func RateLimiter() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.ClientIP()
		now := time.Now()

		raw, _ := rateLimitStore.LoadOrStore(key, &rateLimitEntry{
			count:     0,
			windowEnd: now.Add(rateLimitWindow),
		})
		entry := raw.(*rateLimitEntry)

		entry.mu.Lock()
		if now.After(entry.windowEnd) {
			entry.count = 0
			entry.windowEnd = now.Add(rateLimitWindow)
		}
		entry.count++
		count := entry.count
		entry.mu.Unlock()

		c.Header("X-RateLimit-Limit", "120")
		c.Header("X-RateLimit-Remaining", itoa(rateLimitMaxReqs-count))

		if count > rateLimitMaxReqs {
			util.LogWarn("rate limit exceeded", map[string]interface{}{"ip": key, "count": count})
			c.JSON(429, gin.H{"error": "too many requests", "retry_after": "60s"})
			c.Abort()
			return
		}
		c.Next()
	}
}

func itoa(n int) string {
	if n < 0 {
		return "0"
	}
	buf := make([]byte, 0, 10)
	if n == 0 {
		return "0"
	}
	for n > 0 {
		buf = append([]byte{byte('0' + n%10)}, buf...)
		n /= 10
	}
	return string(buf)
}
