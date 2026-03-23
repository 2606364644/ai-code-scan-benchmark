

package main

import (
	"database/sql"
	"log"
	"os"

	"analytics05/internal/handler"
	"analytics05/internal/middleware"
	"analytics05/internal/repository"
	"analytics05/internal/service"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dbUser := os.Getenv("DB_USER")
	dbPasswd := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dsn := dbUser + ":" + dbPasswd + "@tcp(" + dbHost + ":3306)/analytics?parseTime=true"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()

	analyticsRepo := repository.NewAnalyticsRepository(db)
	metricRepo := repository.NewMetricRepository(db)
	userRepo := repository.NewUserRepository(db)
	dashboardRepo := repository.NewDashboardRepository(db)
	exportRepo := repository.NewExportRepository(db)

	analyticsSvc := service.NewAnalyticsService(analyticsRepo)
	authSvc := service.NewAuthService(userRepo)
	userSvc := service.NewUserService(userRepo)
	dashboardSvc := service.NewDashboardService(dashboardRepo)
	exportSvc := service.NewExportService(exportRepo)

	analyticsHandler := handler.NewAnalyticsHandler(analyticsSvc)
	metricHandler := handler.NewMetricHandler(metricRepo)
	authHandler := handler.NewAuthHandler(authSvc)
	userHandler := handler.NewUserHandler(userSvc)
	dashboardHandler := handler.NewDashboardHandler(dashboardSvc)
	exportHandler := handler.NewExportHandler(exportSvc)

	r := gin.Default()
	r.Use(middleware.CORSMiddleware())
	r.Use(middleware.RequestLogger())
	r.Use(middleware.RateLimiter())

	v1 := r.Group("/api/v1")

	auth := v1.Group("/auth")
	{
		auth.POST("/login", authHandler.Login)
		auth.POST("/refresh", authHandler.RefreshToken)
	}

	authorized := v1.Group("")
	authorized.Use(middleware.AuthMiddleware())
	{

		authorized.GET("/auth/me", authHandler.Me)

		users := authorized.Group("/users")
		{
			users.GET("/", userHandler.List)
			users.GET("/:id", userHandler.GetByID)
			users.POST("/", userHandler.Create)
			users.PUT("/:id", userHandler.Update)
			users.DELETE("/:id", userHandler.Delete)
		}

		analytics := authorized.Group("/analytics")
		{
			analytics.POST("/report", analyticsHandler.Report)
			analytics.GET("/summary", analyticsHandler.Summary)
			analytics.GET("/region", analyticsHandler.RegionBreakdown)
		}

		metrics := authorized.Group("/metrics")
		{
			metrics.GET("/list", metricHandler.ListMetrics)
			metrics.GET("/definition/:name", metricHandler.GetDefinition)
		}

		dashboard := authorized.Group("/dashboard")
		{
			dashboard.GET("/stats", dashboardHandler.GetStats)
			dashboard.GET("/trend", dashboardHandler.GetTrend)
		}

		exports := authorized.Group("/exports")
		{
			exports.POST("/", exportHandler.Export)
			exports.GET("/history", exportHandler.GetHistory)
		}
	}

	if err := r.Run(":8080"); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
