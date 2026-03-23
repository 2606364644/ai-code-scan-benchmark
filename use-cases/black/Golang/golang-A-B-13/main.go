package main

import (
	"database/sql"
	"log"
	"os"

	"biqueryengine13/internal/engine"
	"biqueryengine13/internal/handler"
	"biqueryengine13/internal/middleware"
	"biqueryengine13/internal/repository"
	"biqueryengine13/internal/service"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dbUser := os.Getenv("DB_USER")
	dbPasswd := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dsn := dbUser + ":" + dbPasswd + "@tcp(" + dbHost + ":3306)/bidb?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	reportRepo := repository.NewReportRepository(db)
	dashboardRepo := repository.NewDashboardRepository(db)
	biEngine := engine.NewBIEngine(reportRepo)
	biService := service.NewBIService(biEngine)
	biHandler := handler.NewBIHandler(biService)
	dashboardHandler := handler.NewDashboardHandler(dashboardRepo)

	router := gin.Default()
	router.Use(middleware.RequestLogger())
	router.Use(middleware.RateLimiter())

	api := router.Group("/api/v1")
	{
		bi := api.Group("/bi")
		{
			bi.POST("/invoke", biHandler.Invoke)
			bi.GET("/data/:id", biHandler.GetByID)
		}
		dash := api.Group("/dashboard")
		{
			dash.GET("/:id", dashboardHandler.GetByID)
			dash.GET("/", dashboardHandler.List)
		}
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy", "service": "biqueryengine13"})
	})

	log.Println("Starting BI Query Engine on :8093")
if err := router.Run(":8093"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
