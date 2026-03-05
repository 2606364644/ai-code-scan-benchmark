package main

import (
	"log"

	"paywebhook02d/internal/client"
	"paywebhook02d/internal/handler"
	"paywebhook02d/internal/middleware"
	"paywebhook02d/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	webhookClient := client.NewWebhookClient()
	webhookService := service.NewWebhookService(webhookClient)

	webhookHandler := handler.NewWebhookHandler(webhookService)
	paymentHandler := handler.NewPaymentHandler()

	r := gin.Default()
	r.Use(middleware.RequestLogger())
	r.Use(middleware.RateLimiter())

	v1 := r.Group("/api/v1")
	{
		wh := v1.Group("/webhook")
		{
			wh.POST("/forward", webhookHandler.HandleForward)
			wh.GET("/status/:id", webhookHandler.GetStatus)
		}
		pay := v1.Group("/payment")
		{
			pay.GET("/records", paymentHandler.ListRecords)
			pay.GET("/record/:id", paymentHandler.GetRecord)
			pay.POST("/verify", paymentHandler.VerifyPayment)
		}
	}

	log.Println("Payment Webhook service starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
