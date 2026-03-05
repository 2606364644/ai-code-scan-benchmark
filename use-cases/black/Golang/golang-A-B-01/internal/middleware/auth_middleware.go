package middleware

import (
	"strings"

	"crmcontact01/internal/util"

	"github.com/gin-gonic/gin"
)

const claimsKey = "jwt_claims"

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(401, gin.H{"error": "authorization header required"})
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.JSON(401, gin.H{"error": "invalid authorization format, expected Bearer <token>"})
			c.Abort()
			return
		}

		tokenStr := parts[1]
		claims, err := util.ParseToken(tokenStr)
		if err != nil {
			util.LogWarn("invalid jwt token", map[string]interface{}{
				"ip":    c.ClientIP(),
				"path":  c.Request.URL.Path,
				"error": err.Error(),
			})
			c.JSON(401, gin.H{"error": "invalid or expired token"})
			c.Abort()
			return
		}

		c.Set(claimsKey, claims)
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)
		c.Next()
	}
}

func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("role")
		if !exists {
			c.JSON(403, gin.H{"error": "forbidden"})
			c.Abort()
			return
		}
		if userRole.(string) != role && userRole.(string) != "admin" {
			c.JSON(403, gin.H{"error": "insufficient permissions"})
			c.Abort()
			return
		}
		c.Next()
	}
}

func GetClaims(c *gin.Context) *util.JWTClaims {
	raw, exists := c.Get(claimsKey)
	if !exists {
		return nil
	}
	claims, _ := raw.(*util.JWTClaims)
	return claims
}
