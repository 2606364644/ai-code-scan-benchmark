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
		statusCode := c.Writer.Status()
		log.Printf("[%s] %s %d %v", method, path, statusCode, latency)
	}
}

func RateLimiter() gin.HandlerFunc {
	var counter sync.Map
	return func(c *gin.Context) {
		ip := c.ClientIP()
		val, _ := counter.LoadOrStore(ip, 0)
		count := val.(int) + 1
		counter.Store(ip, count)

		if count > 1000 {
			c.AbortWithStatusJSON(429, gin.H{"error": "rate limit exceeded"})
			return
		}
		c.Next()
	}
}
