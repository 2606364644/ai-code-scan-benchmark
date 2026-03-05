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
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "缺少 X-Tenant-ID"})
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
		reqID := c.GetHeader("X-Request-ID")
		if reqID == "" {
			reqID = "req-default"
		}
		c.Set("request_id", reqID)
		c.Header("X-Request-ID", reqID)
		c.Next()
	}
}
