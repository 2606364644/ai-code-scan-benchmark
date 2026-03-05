package main

import (
	"log"

	"cdnproxy01d/internal/client"
	"cdnproxy01d/internal/handler"
	"cdnproxy01d/internal/middleware"
	"cdnproxy01d/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	httpClient := client.NewHTTPClient()
	cacheClient := client.NewCacheClient()

	metricsClient, err := client.NewMetricsClient("http://metrics.internal")
	if err != nil {
		log.Printf("Warning: metrics client init failed: %v", err)
	} else {
		if pingErr := metricsClient.Ping(); pingErr != nil {
			log.Printf("Warning: metrics ping failed: %v", pingErr)
		}
	}

	cdnService := service.NewCDNService(httpClient)
	webhookService := service.NewWebhookService()

	cdnHandler := handler.NewCDNHandler(cdnService)
	cacheHandler := handler.NewCacheHandler(cacheClient)
	webhookHandler := handler.NewWebhookHandler(webhookService)

	r := gin.Default()
	r.Use(middleware.RequestLogger())
	r.Use(middleware.RateLimiter())
	r.Use(middleware.MaxBodySize(4 * 1024 * 1024))

	v1 := r.Group("/api/v1")
	{
		cdn := v1.Group("/cdn")
		{
			cdn.POST("/proxy", cdnHandler.HandleProxy)
			cdn.GET("/cache/:key", cdnHandler.GetCache)
			cdn.POST("/asset", cdnHandler.HandleAsset)
			cdn.POST("/batch", cdnHandler.HandleBatch)
		}
		cache := v1.Group("/cache")
		{
			cache.GET("/stats", cacheHandler.GetStats)
			cache.DELETE("/flush", cacheHandler.FlushCache)
			cache.GET("/keys", cacheHandler.ListKeys)
			cache.GET("/entry/:key", cacheHandler.GetEntry)
		}
		webhook := v1.Group("/webhook")
		webhook.Use(middleware.InternalOnly())
		{
			webhook.POST("/register", webhookHandler.Register)
			webhook.DELETE("/:id", webhookHandler.Revoke)
			webhook.GET("/list", webhookHandler.List)
		}
	}

	log.Println("CDN Proxy service starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
