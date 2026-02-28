package main

import (
	"log"
	"sqlinjection11/internal/handler"
	"sqlinjection11/internal/repository"
	"sqlinjection11/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// NO PROTECTION - SQL Injection via GORM Joins() method
// This test case demonstrates SQL injection in permission check queries
// SOURCE: resource_type query parameter from HTTP request
// SINK POINT: gorm.Joins() method (JOIN clause constructed from user input)
func main() {
	dsn := "root:password@tcp(127.0.0.1:3306)/testdb?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	permRepo := repository.NewPermissionRepository(db)
	permService := service.NewPermissionService(permRepo)
	permController := handler.NewPermissionController(permService)

	router := gin.Default()

	api := router.Group("/api")
	{
		perms := api.Group("/permissions")
		{
			// VULNERABLE ENDPOINT - SOURCE: resource_type, user_id query params
			perms.GET("/check", permController.CheckPermission) // SOURCE: resource_type, user_id params
		}
	}

	log.Println("Server starting on :8088...")
	log.Println("WARNING: This application contains intentional SQL injection vulnerabilities for testing purposes")
	log.Println("SINK POINT: GORM Joins() method - JOIN clause string contains user-controlled resource_type")
	router.Run(":8088")
}
