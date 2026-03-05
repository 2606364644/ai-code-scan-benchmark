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
		path := c.Request.URL.Path
		method := c.Request.Method
		c.Next()
		latency := time.Since(start)
		log.Printf("[%s] %s %d %v", method, path, c.Writer.Status(), latency)
	}
}

func RateLimiter() gin.HandlerFunc {
	var (
		mu      sync.Mutex
		counter = make(map[string]int)
	)
	return func(c *gin.Context) {
		ip := c.ClientIP()
		mu.Lock()
		counter[ip]++
		count := counter[ip]
		mu.Unlock()
		if count > 1000 {
			c.AbortWithStatusJSON(429, gin.H{"error": "rate limit exceeded"})
			return
		}
		c.Next()
	}
}
