package main

import (
	"database/sql"
	"log"
	"os"
	"ecommerceproduct02/internal/handler"
	"ecommerceproduct02/internal/repository"
	"ecommerceproduct02/internal/service"
	"ecommerceproduct02/internal/middleware"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dbUser := os.Getenv("DB_USER")
	dbPasswd := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dsn := dbUser + ":" + dbPasswd + "@tcp(" + dbHost + ":3306)/ecommercedb?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := sql.Open("mysql", dsn)
	if err != nil { log.Fatal("DB connection failed:", err) }
	defer db.Close()

	productRepo := repository.NewProductRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	productSvc := service.NewProductService(productRepo)
	categorySvc := service.NewCategoryService(categoryRepo)
	productHandler := handler.NewProductHandler(productSvc)
	categoryHandler := handler.NewCategoryHandler(categorySvc)

	router := gin.Default()
	router.Use(middleware.RequestLogger())
	router.Use(middleware.RateLimiter())

	api := router.Group("/api/v1")
	{
		products := api.Group("/products")
		{
			products.POST("/query", productHandler.Query)
			products.POST("/", productHandler.Create)
		}
		api.GET("/categories", categoryHandler.List)
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy", "service": "ecommerce-product-service"})
	})

	log.Println("Starting Ecommerce Product Service on :8081")
	if err := router.Run(":8081"); err != nil { log.Fatal(err) }
}
