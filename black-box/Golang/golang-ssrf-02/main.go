package main

import (
	"log"
	"ssrf02/internal/handler"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize Gin router
	router := gin.Default()

	// Initialize controller
	proxyController := handler.NewProxyController()

	// API routes
	api := router.Group("/api")
	{
		// Proxy endpoint - SINGLE SOURCE POINT
		api.POST("/proxy", proxyController.ProxyRequest)
	}

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "proxy-service",
			"version": "1.0.0",
		})
	})

	// Start server
	log.Println("Starting Proxy Service on :8080")
	log.Println("Endpoints:")
	log.Println("  POST /api/proxy - Proxy request to target URL (SIMPLIFIED - Single entry point)")
	log.Println("")
	log.Println("VULNERABILITY: SSRF with incomplete protection")
	log.Println("Bypass methods:")
	log.Println("  - Mixed case protocols: hTTp://")
	log.Println("  - IP encoding: 127.1, 0x7f000001")
	log.Println("  - IPv6 localhost: [::1]")
	log.Println("  - Domain bypass: evil.com/api.trusted.com")

	if err := router.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
