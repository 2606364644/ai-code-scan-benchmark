package main

import (
	"log"

	"healthprobe03d/internal/client"
	"healthprobe03d/internal/handler"
	"healthprobe03d/internal/middleware"
	"healthprobe03d/internal/service"
	"healthprobe03d/internal/worker"

	"github.com/gin-gonic/gin"
)

func main() {
	httpClient := client.NewHTTPClient()
	probeWorker := worker.NewProbeWorker(httpClient)
	probeWorker.Start()

	probeService := service.NewProbeService(probeWorker)

	probeHandler := handler.NewProbeHandler(probeService)
	healthHandler := handler.NewHealthHandler()

	r := gin.Default()
	r.Use(middleware.RequestLogger())
	r.Use(middleware.RateLimiter())

	v1 := r.Group("/api/v1")
	{
		probe := v1.Group("/probe")
		{
			probe.POST("/process", probeHandler.HandleProcess)
			probe.GET("/status", probeHandler.GetStatus)
		}
		health := v1.Group("/health")
		{
			health.GET("/check", healthHandler.HealthCheck)
			health.GET("/services", healthHandler.ListServices)
			health.GET("/service/:name", healthHandler.GetServiceHealth)
		}
	}

	log.Println("Health Probe service starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
