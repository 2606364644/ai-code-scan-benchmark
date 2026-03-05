package middleware

import (
	"log"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		duration := time.Since(start)
		log.Printf("[%s] %s %s %d %v",
			c.Request.Method,
			c.Request.URL.Path,
			c.ClientIP(),
			c.Writer.Status(),
			duration,
		)
	}
}

type rateBucket struct {
	times []time.Time
	mu    sync.Mutex
}

var (
	rateMap    sync.Map
	rateLimit  = 60
	rateWindow = time.Minute
)

func getBucket(ip string) *rateBucket {
	v, _ := rateMap.LoadOrStore(ip, &rateBucket{})
	return v.(*rateBucket)
}

func RateLimiter() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		bucket := getBucket(ip)
		now := time.Now()

		bucket.mu.Lock()
		var valid []time.Time
		for _, t := range bucket.times {
			if now.Sub(t) < rateWindow {
				valid = append(valid, t)
			}
		}
		valid = append(valid, now)
		bucket.times = valid
		count := len(valid)
		bucket.mu.Unlock()

		if count > rateLimit {
			c.AbortWithStatusJSON(429, gin.H{"error": "rate limit exceeded"})
			return
		}
		c.Next()
	}
}
