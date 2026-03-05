package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"filescan02b/internal/executor"
	"filescan02b/internal/handler"
	"filescan02b/internal/middleware"
)

func main() {
	r := gin.Default()

	scanExec := executor.NewScanExecutor()
	scanHandler := handler.NewScanHandler(scanExec)
	quarantineHandler := handler.NewQuarantineHandler()

	r.Use(middleware.RequestLogger())
	r.Use(middleware.RateLimiter())

	api := r.Group("/api/v1")
	api.Use(middleware.AuthChecker())
	{
		scan := api.Group("/scan")
		{
			scan.POST("/submit", scanHandler.SubmitScan)
			scan.GET("/results/:id", scanHandler.GetResults)
		}
		q := api.Group("/quarantine")
		{
			q.GET("/list", quarantineHandler.ListQuarantine)
			q.DELETE("/item/:id", quarantineHandler.DeleteItem)
		}
	}

	srv := &http.Server{Addr: ":8081", Handler: r}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
