package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func TenantAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID := c.GetHeader("X-Tenant-ID")
		if tenantID == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "缺少 X-Tenant-ID 头"})
			c.Abort()
			return
		}

		var sb strings.Builder
		for _, ch := range tenantID {
			if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') ||
				(ch >= '0' && ch <= '9') || ch == '-' || ch == '_' {
				sb.WriteRune(ch)
			}
		}
		cleaned := sb.String()
		if cleaned == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "无效的 Tenant ID"})
			c.Abort()
			return
		}
		c.Set("tenant_id", cleaned)
		c.Next()
	}
}

func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = generateRequestID()
		}
		c.Set("request_id", requestID)
		c.Header("X-Request-ID", requestID)
		c.Next()
	}
}

func generateRequestID() string {

	return "req-" + strings.Replace(strings.ToLower("xxxxxxxxxxxxxxxx"), "x", "a", -1)
}
