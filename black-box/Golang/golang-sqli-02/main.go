package main

import (
	"log"
	"sqlinjection02/internal/handler"
	"sqlinjection02/internal/repository"
	"sqlinjection02/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// INCOMPLETE PROTECTION - GORM Order() parameter SQL injection
// This test case demonstrates a GORM-specific vulnerability where Order(), Group() methods
// are vulnerable to SQL injection even when other parameters use prepared statements
func main() {
	// Initialize GORM database connection
	dsn := "root:password@tcp(127.0.0.1:3306)/testdb?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Initialize repository, service, and controller
	productRepo := repository.NewProductRepository(db)
	productService := service.NewProductService(productRepo)
	productController := handler.NewProductController(productService)

	// Setup Gin router
	router := gin.Default()

	// API routes - Single entry point for the vulnerability
	api := router.Group("/api")
	{
		products := api.Group("/products")
		{
			// VULNERABLE ENDPOINT - Single source point
			products.GET("/list", productController.ListProducts) // SOURCE: sortBy param
		}
	}

	log.Println("Server starting on :8081...")
	log.Println("⚠️  WARNING: This application contains GORM Order() SQL injection vulnerability")
	log.Println("⚠️  It has INCOMPLETE protection that can be bypassed")
	router.Run(":8081")
}
