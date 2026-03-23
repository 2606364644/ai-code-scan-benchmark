package main

import (
	"database/sql"
	"log"
	"os"

	"behaviorlog10/internal/handler"
	"behaviorlog10/internal/middleware"
	"behaviorlog10/internal/repository"
	"behaviorlog10/internal/service"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dbUser := os.Getenv("DB_USER")
	dbPasswd := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dsn := dbUser + ":" + dbPasswd + "@tcp(" + dbHost + ":3306)/logdb?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	logRepo := repository.NewLogRepository(db)
	userRepo := repository.NewUserRepository(db)
	logService := service.NewLogService(logRepo)
	logHandler := handler.NewLogHandler(logService)
	userHandler := handler.NewUserHandler(userRepo)

	router := gin.Default()
	router.Use(middleware.RequestLogger())
	router.Use(middleware.RateLimiter())

	api := router.Group("/api/v1")
	{
		logs := api.Group("/logs")
		{
			logs.POST("/search", logHandler.Search)
			logs.GET("/count", logHandler.Count)
			logs.GET("/recent", logHandler.Recent)
		}
		users := api.Group("/users")
		{
			users.GET("/:id", userHandler.GetByID)
			users.GET("/", userHandler.List)
		}
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy", "service": "behaviorlog10"})
	})

	log.Println("Starting Behavior Log Service on :8090")
	if err := router.Run(":8090"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
