package main

import (
	"database/sql"
	"log"
	"os"

	"multitenant12/internal/handler"
	"multitenant12/internal/middleware"
	"multitenant12/internal/repository"
	"multitenant12/internal/service"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dbUser := os.Getenv("DB_USER")
	dbPasswd := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dsn := dbUser + ":" + dbPasswd + "@tcp(" + dbHost + ":3306)/tenantdb?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	tenantRepo := repository.NewTenantRepository(db)
	resourceRepo := repository.NewResourceRepository(db)
	tenantService := service.NewTenantService(tenantRepo)
	tenantHandler := handler.NewTenantHandler(tenantService)
	resourceHandler := handler.NewResourceHandler(resourceRepo)

	router := gin.Default()
	router.Use(middleware.RequestLogger())
	router.Use(middleware.RateLimiter())

	api := router.Group("/api/v1")
	{
		tenant := api.Group("/tenant")
		{
			tenant.POST("/query", tenantHandler.Query)
			tenant.GET("/:id", tenantHandler.GetByID)
		}
		resources := api.Group("/resources")
		{
			resources.GET("/:tenant_id", resourceHandler.ListByTenant)
			resources.GET("/count", resourceHandler.Count)
		}
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy", "service": "multitenant12"})
	})

	log.Println("Starting Multi-Tenant Service on :8092")
if err := router.Run(":8092"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
