package middleware

import (
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		duration := time.Since(start)
		log.Printf("[%s] %s %s - %d (%v)",
			c.Request.Method,
			c.Request.Host,
			c.Request.URL.Path,
			c.Writer.Status(),
			duration,
		)
	}
}

type rateLimiter struct {
	mu       sync.Mutex
	counters map[string]int
	reset    time.Time
}

var limiter = &rateLimiter{
	counters: make(map[string]int),
	reset:    time.Now().Add(time.Minute),
}

func RateLimiter() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		limiter.mu.Lock()
		if time.Now().After(limiter.reset) {
			limiter.counters = make(map[string]int)
			limiter.reset = time.Now().Add(time.Minute)
		}
		limiter.counters[ip]++
		count := limiter.counters[ip]
		limiter.mu.Unlock()
		if count > 100 {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "rate limit exceeded"})
			return
		}
		c.Next()
	}
}

func AuthChecker() gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing API key"})
			return
		}
		c.Next()
	}
}
