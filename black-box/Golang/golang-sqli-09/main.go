package main

import (
	"log"
	"sqlinjection09/internal/handler"
	"sqlinjection09/internal/repository"
	"sqlinjection09/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// NO PROTECTION - SQL Injection via GORM Table() method
// This test case demonstrates SQL injection in log query operations
// SOURCE: module query parameter from HTTP request
// SINK POINT: gorm.Table() method (table name constructed from user input)
func main() {
	dsn := "root:password@tcp(127.0.0.1:3306)/testdb?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	logRepo := repository.NewLogRepository(db)
	logService := service.NewLogService(logRepo)
	logController := handler.NewLogController(logService)

	router := gin.Default()

	api := router.Group("/api")
	{
		logs := api.Group("/logs")
		{
			// VULNERABLE ENDPOINT - SOURCE: module, start, end query params
			logs.GET("/query", logController.QueryLogs) // SOURCE: module, start, end params
		}
	}

	log.Println("Server starting on :8086...")
	log.Println("WARNING: This application contains intentional SQL injection vulnerabilities for testing purposes")
	log.Println("SINK POINT: GORM Table() method - table name 'logs_' + module is user-controlled")
	router.Run(":8086")
}
