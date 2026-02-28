package main

import (
	"log"
	"sqlinjection08/internal/handler"
	"sqlinjection08/internal/repository"
	"sqlinjection08/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// BYPASSABLE PROTECTION - SQL Injection via GORM Select() method
// Protection: per-field regex character set validation ^[a-zA-Z_][a-zA-Z0-9_]*$
// FLAW: character-set validity != semantic safety
//   - Field names like "password", "secret_token" match the regex and are "valid"
//   - Attacker can enumerate sensitive column names to extract protected data
//   - This is an information disclosure vulnerability, not prevented by character validation
// SOURCE: fields query parameter from HTTP request
// SINK POINT: gorm.Select() method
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
			// ENDPOINT WITH BYPASSABLE PROTECTION
			export.GET("/records", exportController.ExportRecords)
		}
	}

	log.Println("Server starting on :8085...")
	log.Println("WARNING: This application contains intentional SQL injection vulnerabilities for testing purposes")
	log.Println("PROTECTION FLAW: Regex validates characters but not semantics - 'password' passes ^[a-zA-Z_][a-zA-Z0-9_]*$")
	router.Run(":8085")
}
