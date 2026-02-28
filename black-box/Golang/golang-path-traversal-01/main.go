package main

import (
	"log"
	"pathtraversal01/internal/handler"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize Gin router
	router := gin.Default()

	// Initialize controller
	fileController := handler.NewFileController()

	// API routes
	api := router.Group("/api")
	{
		// File operation endpoints
		files := api.Group("/files")
		{
			// SOURCE POINT: Read file
			files.POST("/read", fileController.ReadFile)
		}
	}

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "file-service",
			"version": "1.0.0",
		})
	})

	// Start server
	log.Println("Starting File Service on :8080")
	log.Println("Endpoints:")
	log.Println("  POST /api/files/read - Read file content")
	log.Println("")
	log.Println("VULNERABILITY: Path Traversal (No Protection)")
	log.Println("Attack examples:")
	log.Println("  - Read: {\"file_path\": \"../../../etc/passwd\"}")

	if err := router.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
