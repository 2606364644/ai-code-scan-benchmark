

package main

import (
	"database/sql"
	"log"
	"os"

	"alertrule08/internal/handler"
	"alertrule08/internal/middleware"
	"alertrule08/internal/repository"
	"alertrule08/internal/service"
	"alertrule08/internal/worker"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dbUser := os.Getenv("DB_USER")
	dbPasswd := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dsn := dbUser + ":" + dbPasswd + "@tcp(" + dbHost + ":3306)/alertdb?parseTime=true"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()

	alertRepo := repository.NewAlertRepository(db)
	metricRepo := repository.NewMetricRepository(db)

	alertWorker := worker.NewAlertWorker(alertRepo, 10)
	alertWorker.Start()
	defer alertWorker.Stop()

	alertSvc := service.NewAlertService(alertWorker)
	alertHandler := handler.NewAlertHandler(alertSvc)
	metricHandler := handler.NewMetricHandler(metricRepo)

	r := gin.Default()
	r.Use(middleware.RequestLogger())
	r.Use(middleware.RateLimiter())

	v1 := r.Group("/api/v1")
	{
		alerts := v1.Group("/alerts")
		{
			alerts.POST("/check", alertHandler.Check)
			alerts.GET("/rules", alertHandler.ListRules)
		}
		metrics := v1.Group("/metrics")
		{
			metrics.GET("/list", metricHandler.ListMetrics)
			metrics.GET("/:name", metricHandler.GetByName)
		}
	}

	if err := r.Run(":8083"); err != nil {
		log.Fatalf("server error: %v", err)
	}
}