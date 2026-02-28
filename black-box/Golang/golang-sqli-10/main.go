package main

import (
	"log"
	"sqlinjection10/internal/handler"
	"sqlinjection10/internal/repository"
	"sqlinjection10/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// BYPASSABLE PROTECTION - SQL Injection via GORM Table() method
// Protection: module validated with exact whitelist (safe), date_suffix only checked with HasPrefix("_")
// FLAW: date_suffix validation is insufficient
//   - "_20240101 UNION SELECT ..." starts with "_" and has length <= 20, passes HasPrefix check
// SOURCE: module and date_suffix query parameters from HTTP request
// SINK POINT: gorm.Table() method - table name constructed from both parameters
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
			// ENDPOINT WITH BYPASSABLE PROTECTION
			logs.GET("/query", logController.QueryLogs)
		}
	}

	log.Println("Server starting on :8087...")
	log.Println("WARNING: This application contains intentional SQL injection vulnerabilities for testing purposes")
	log.Println("PROTECTION FLAW: module is safe (exact whitelist), but date_suffix uses HasPrefix('_') which allows '_20240101 UNION SELECT...'")
	router.Run(":8087")
}
