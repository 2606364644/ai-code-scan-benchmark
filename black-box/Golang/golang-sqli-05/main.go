package main

import (
	"log"
	"sqlinjection05/internal/handler"
	"sqlinjection05/internal/repository"
	"sqlinjection05/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// NO PROTECTION - SQL Injection via GORM Group() and Having() methods
// This test case demonstrates SQL injection in report/aggregation queries
// SOURCE: group_by and having query parameters from HTTP request
// SINK POINT: gorm.Group() and gorm.Having() methods (direct string injection)
func main() {
	dsn := "root:password@tcp(127.0.0.1:3306)/testdb?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	salesRepo := repository.NewSalesRepository(db)
	salesService := service.NewSalesService(salesRepo)
	salesController := handler.NewSalesController(salesService)

	router := gin.Default()

	api := router.Group("/api")
	{
		reports := api.Group("/reports")
		{
			// VULNERABLE ENDPOINT - SOURCE: group_by and having query params
			reports.GET("/sales", salesController.GetSalesReport) // SOURCE: group_by, having params
		}
	}

	log.Println("Server starting on :8082...")
	log.Println("WARNING: This application contains intentional SQL injection vulnerabilities for testing purposes")
	log.Println("SINK POINT: GORM Group() and Having() methods - direct string injection")
	router.Run(":8082")
}
