package main

import (
	"log"
	"sqlinjection06/internal/handler"
	"sqlinjection06/internal/repository"
	"sqlinjection06/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// BYPASSABLE PROTECTION - SQL Injection via GORM Group() and Having() methods
// Protection: strings.HasPrefix prefix whitelist validation
// FLAW 1: "category,SLEEP(5)--" has valid prefix "category" and passes HasPrefix check
// FLAW 2: having check uses strings.Contains for aggregate functions - allows appending UNION after valid content
// SOURCE: group_by and having query parameters from HTTP request
// SINK POINT: gorm.Group() and gorm.Having() methods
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
			// ENDPOINT WITH BYPASSABLE PROTECTION
			reports.GET("/sales", salesController.GetSalesReport)
		}
	}

	log.Println("Server starting on :8083...")
	log.Println("WARNING: This application contains intentional SQL injection vulnerabilities for testing purposes")
	log.Println("PROTECTION FLAW: HasPrefix allows 'category,SLEEP(5)--' because it starts with 'category'")
	router.Run(":8083")
}
