package main

import (
	"log"
	"sqlinjection07/internal/handler"
	"sqlinjection07/internal/repository"
	"sqlinjection07/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// NO PROTECTION - SQL Injection via GORM Select() method
// This test case demonstrates SQL injection in data export queries
// SOURCE: fields query parameter from HTTP request
// SINK POINT: gorm.Select() method (direct string injection)
func main() {
	dsn := "root:password@tcp(127.0.0.1:3306)/testdb?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	exportRepo := repository.NewExportRepository(db)
	exportService := service.NewExportService(exportRepo)
	exportController := handler.NewExportController(exportService)

	router := gin.Default()

	api := router.Group("/api")
	{
		export := api.Group("/export")
		{
			// VULNERABLE ENDPOINT - SOURCE: fields query param
			export.GET("/records", exportController.ExportRecords) // SOURCE: fields param
		}
	}

	log.Println("Server starting on :8084...")
	log.Println("WARNING: This application contains intentional SQL injection vulnerabilities for testing purposes")
	log.Println("SINK POINT: GORM Select() method - direct string injection via fields parameter")
	router.Run(":8084")
}
