package main

import (
	"database/sql"
	"log"
	"os"
	"hrsearch04/internal/handler"
	"hrsearch04/internal/repository"
	"hrsearch04/internal/service"
	"hrsearch04/internal/middleware"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dbUser := os.Getenv("DB_USER")
	dbPasswd := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dsn := dbUser + ":" + dbPasswd + "@tcp(" + dbHost + ":3306)/hrdb?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := sql.Open("mysql", dsn)
	if err != nil { log.Fatal("DB connection failed:", err) }
	defer db.Close()

	employeeRepo := repository.NewEmployeeRepository(db)
	deptRepo := repository.NewDepartmentRepository(db)
	employeeSvc := service.NewEmployeeService(employeeRepo)
	deptSvc := service.NewDepartmentService(deptRepo)
	employeeHandler := handler.NewEmployeeHandler(employeeSvc)
	deptHandler := handler.NewDepartmentHandler(deptSvc)

	router := gin.Default()
	router.Use(middleware.RequestLogger())
	router.Use(middleware.RateLimiter())

	api := router.Group("/api/v1")
	{
		api.POST("/employees/search", employeeHandler.Search)
		api.GET("/departments", deptHandler.List)
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy", "service": "hr-search-service"})
	})

	log.Println("Starting HR Search Service on :8083")
	if err := router.Run(":8083"); err != nil { log.Fatal(err) }
}
