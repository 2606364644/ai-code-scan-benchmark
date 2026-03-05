package main

import (
	"alertinjection03/internal/handler"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	alertController := handler.NewAlertController()

	api := router.Group("/api")
	{
		alerts := api.Group("/alerts")
		{
			alerts.POST("/trigger", alertController.TriggerAlert)
		}
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "alert-service",
			"version": "1.0.0",
		})
	})

	log.Println("Starting Alert Service on :8080")
	log.Println("Endpoints:")
	log.Println("  POST /api/alerts/trigger - Trigger an alert")
	log.Println("")
	if err := router.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
