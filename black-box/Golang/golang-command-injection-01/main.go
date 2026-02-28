package main

import (
	"commandinjection01/internal/handler"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize Gin router
	router := gin.Default()

	// Initialize controller
	systemController := handler.NewSystemController()

	// API routes
	api := router.Group("/api")
	{
		// System endpoints
		system := api.Group("/system")
		{
			// SOURCE POINT: Ping host
			system.POST("/ping", systemController.PingHost)
		}
	}

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "system-service",
			"version": "1.0.0",
		})
	})

	// Start server
	log.Println("Starting System Service on :8080")
	log.Println("Endpoints:")
	log.Println("  POST /api/system/ping - Ping a host")
	log.Println("")
	log.Println("VULNERABILITY: Command Injection")
	log.Println("Attack example:")
	log.Println("  Ping: {\"host\": \"127.0.0.1 && whoami\"}")

	if err := router.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
