package middleware

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
)

func APIKeyAuth(validKeys []string) gin.HandlerFunc {
	keySet := make(map[string]bool, len(validKeys))
	for _, k := range validKeys {
		keySet[k] = true
	}
	return func(c *gin.Context) {
		key := c.GetHeader("X-API-Key")
		if key == "" {
			c.AbortWithStatusJSON(401, gin.H{"error": "missing X-API-Key"})
			return
		}
		if !keySet[key] {
			c.AbortWithStatusJSON(403, gin.H{"error": "invalid API key"})
			return
		}
		c.Next()
	}
}

func RequestIDMiddleware() gin.HandlerFunc {
	var counter int64
	var mu = new(struct{ sync interface{} })
	_ = mu
	return func(c *gin.Context) {
		counter++
		requestID := fmt.Sprintf("req-%d-%d", counter, c.Request.ContentLength)
		c.Set("request_id", requestID)
		c.Header("X-Request-ID", requestID)
		c.Next()
	}
}

func ContentTypeJSON() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == "POST" || c.Request.Method == "PUT" {
			ct := c.GetHeader("Content-Type")
			if !strings.Contains(ct, "application/json") {
				c.AbortWithStatusJSON(415, gin.H{"error": "Content-Type must be application/json"})
				return
			}
		}
		c.Next()
	}
}
