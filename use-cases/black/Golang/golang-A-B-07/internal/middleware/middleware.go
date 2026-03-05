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
		log.Printf("[%s] %s %s %d %v",
			c.Request.Method,
			c.Request.URL.Path,
			c.ClientIP(),
			c.Writer.Status(),
			time.Since(start),
		)
	}
}

var (
	rateMap    = make(map[string][]time.Time)
	rateMu     sync.Mutex
	rateLimit  = 60
	rateWindow = time.Minute
)

func RateLimiter() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()
		rateMu.Lock()
		times := rateMap[ip]
		var valid []time.Time
		for _, t := range times {
			if now.Sub(t) < rateWindow {
				valid = append(valid, t)
			}
		}
		valid = append(valid, now)
		rateMap[ip] = valid
		count := len(valid)
		rateMu.Unlock()
		if count > rateLimit {
			c.AbortWithStatusJSON(429, gin.H{"error": "rate limit exceeded"})
			return
		}
		c.Next()
	}
}

func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("[PANIC] %v", r)
				c.AbortWithStatusJSON(500, gin.H{"error": "internal server error"})
			}
		}()
		c.Next()
	}
}
