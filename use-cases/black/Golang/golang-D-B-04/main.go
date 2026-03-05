package main

import (
	"log"

	"apigateway04d/internal/client"
	"apigateway04d/internal/engine"
	"apigateway04d/internal/handler"
	"apigateway04d/internal/middleware"
	"apigateway04d/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	forwarder := client.NewForwarder()
	gatewayEngine := engine.NewGatewayEngine(forwarder)
	gatewayService := service.NewGatewayService(gatewayEngine)

	gatewayHandler := handler.NewGatewayHandler(gatewayService)
	routeHandler := handler.NewRouteHandler()

	r := gin.Default()
	r.Use(middleware.RequestLogger())
	r.Use(middleware.RateLimiter())

	v1 := r.Group("/api/v1")
	{
		gw := v1.Group("/gateway")
		{
			gw.POST("/invoke", gatewayHandler.HandleInvoke)
			gw.GET("/routes", gatewayHandler.ListRoutes)
		}
		routes := v1.Group("/routes")
		{
			routes.GET("/", routeHandler.ListRoutes)
			routes.POST("/", routeHandler.CreateRoute)
			routes.GET("/:id", routeHandler.GetRoute)
			routes.DELETE("/:id", routeHandler.DeleteRoute)
		}
	}

	log.Println("API Gateway service starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
