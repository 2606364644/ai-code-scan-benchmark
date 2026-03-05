package middleware

import (
	"fmt"
	"net/http"
	"regexp"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

var tenantIDRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

func TenantAuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		tenantID := ctx.GetHeader("X-Tenant-ID")
		if tenantID == "" {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "缺少 X-Tenant-ID Header",
			})
			return
		}

		if !tenantIDRegex.MatchString(tenantID) {
			ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"code":    400,
				"message": "X-Tenant-ID 格式非法，只允许字母、数字、下划线和连字符",
			})
			return
		}

		ctx.Set("tenant_id", tenantID)
		ctx.Next()
	}
}

func RequestIDMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		requestID := ctx.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = generateRequestID()
		}
		ctx.Set("request_id", requestID)
		ctx.Header("X-Request-ID", requestID)
		ctx.Next()
	}
}

type rateLimiter struct {
	mu       sync.Mutex
	counters map[string]*rateLimitEntry
	limit    int
}

type rateLimitEntry struct {
	count    int
	resetAt  time.Time
}

var globalLimiter = &rateLimiter{
	counters: make(map[string]*rateLimitEntry),
}

func RateLimitMiddleware(limit int) gin.HandlerFunc {
	limiter := &rateLimiter{
		counters: make(map[string]*rateLimitEntry),
		limit:    limit,
	}
	return func(ctx *gin.Context) {
		clientIP := ctx.ClientIP()
		now := time.Now()

		limiter.mu.Lock()
		entry, ok := limiter.counters[clientIP]
		if !ok || now.After(entry.resetAt) {
			limiter.counters[clientIP] = &rateLimitEntry{
				count:   1,
				resetAt: now.Add(time.Minute),
			}
			limiter.mu.Unlock()
			ctx.Next()
			return
		}

		entry.count++
		if entry.count > limiter.limit {
			limiter.mu.Unlock()
			ctx.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"code":    429,
				"message": "请求过于频繁，请稍后再试",
			})
			return
		}
		limiter.mu.Unlock()
		ctx.Next()
	}
}

func generateRequestID() string {
	now := time.Now().UnixNano()
	return fmt.Sprintf("%x", now)
}
