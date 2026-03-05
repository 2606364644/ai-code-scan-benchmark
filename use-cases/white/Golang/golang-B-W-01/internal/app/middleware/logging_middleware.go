package middleware

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func AccessLogMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		start := time.Now()
		path := ctx.Request.URL.Path
		method := ctx.Request.Method

		ctx.Next()

		latency := time.Since(start)
		statusCode := ctx.Writer.Status()
		requestID, _ := ctx.Get("request_id")
		tenantID, _ := ctx.Get("tenant_id")

		log.Printf("[ACCESS] request_id=%v tenant_id=%v method=%s path=%s status=%d latency=%s",
			requestID, tenantID, method, path, statusCode, latency)

		if len(ctx.Errors) > 0 {
			for _, e := range ctx.Errors {
				log.Printf("[ERROR] request_id=%v error=%s", requestID, e.Error())
			}
		}
	}
}

func RecoveryMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				requestID, _ := ctx.Get("request_id")
				log.Printf("[PANIC] request_id=%v recovered: %v", requestID, r)

				ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"code":    500,
					"message": fmt.Sprintf("服务器内部错误"),
				})
			}
		}()
		ctx.Next()
	}
}
