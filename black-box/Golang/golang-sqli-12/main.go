package main

import (
	"log"
	"sqlinjection12/internal/handler"
	"sqlinjection12/internal/repository"
	"sqlinjection12/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// BYPASSABLE PROTECTION - SQL Injection via GORM Joins() method
// Protection: resource_id uses strconv.Atoi (safe integer conversion), extra_condition uses HasPrefix whitelist
// FLAW: extra_condition validation uses HasPrefix which only checks the beginning
//   - "status = 'active' AND SLEEP(5)--" starts with "status =" and passes HasPrefix check
// SOURCE: resource_id, user_id, extra_condition query parameters from HTTP request
// SINK POINT: gorm.Joins() method - JOIN clause constructed from resource_id and extra_condition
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
			// ENDPOINT WITH BYPASSABLE PROTECTION
			perms.GET("/check", permController.CheckPermission)
		}
	}

	log.Println("Server starting on :8089...")
	log.Println("WARNING: This application contains intentional SQL injection vulnerabilities for testing purposes")
	log.Println("PROTECTION FLAW: resource_id is safe (strconv.Atoi), but extra_condition HasPrefix can be bypassed")
	router.Run(":8089")
}
