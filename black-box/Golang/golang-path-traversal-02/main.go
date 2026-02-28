package main

import (
	"log"
	"pathtraversal02/internal/handler"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize Gin router
	router := gin.Default()

	// Initialize controller
	configController := handler.NewConfigController()

	// API routes
	api := router.Group("/api")
	{
		// Configuration endpoint
		config := api.Group("/config")
		{
			// SOURCE POINT: Single API endpoint for reading config
			config.POST("/read", configController.ReadConfig)
		}
	}

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "config-service",
			"version": "1.0.0",
		})
	})

	// Start server
	log.Println("Starting Config Service on :8080")
	log.Println("Endpoint:")
	log.Println("  POST /api/config/read - Read configuration file")
	log.Println("")
	log.Println("VULNERABILITY: Path Traversal with Incomplete Protection")
	log.Println("Protection measures:")
	log.Println("  - \"..\" removal (single-pass)")
	log.Println("  - Path prefix check (without normalization)")
	log.Println("")
	log.Println("Bypass methods:")
	log.Println("  - Double encoding: \"....//\" becomes \"../\" after sanitization")
	log.Println("  - Nested traversal: \"....//.....//\" becomes \"../../\" after sanitization")
	log.Println("")
	log.Println("Attack example:")
	log.Println("  POST /api/config/read")
	log.Println("  {\"config_name\": \"....//....//....//etc/passwd.conf\"}")

	if err := router.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
