package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"netdiag01b/internal/executor"
	"netdiag01b/internal/handler"
	"netdiag01b/internal/middleware"
)

func main() {
	r := gin.Default()

	netExec := executor.NewNetworkExecutor()
	diagHandler := handler.NewDiagHandler(netExec)
	networkHandler := handler.NewNetworkHandler()

	r.Use(middleware.RequestLogger())
	r.Use(middleware.RateLimiter())

	api := r.Group("/api/v1")
	api.Use(middleware.AuthChecker())
	{
		diag := api.Group("/diag")
		{
			diag.POST("/run", diagHandler.RunDiag)
			diag.GET("/history", diagHandler.GetHistory)
		}
		net := api.Group("/network")
		{
			net.GET("/interfaces", networkHandler.GetInterfaces)
			net.GET("/routes", networkHandler.GetRoutes)
		}
	}

	srv := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
