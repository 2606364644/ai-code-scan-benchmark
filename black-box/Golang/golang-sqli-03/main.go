package main

import (
	"database/sql"
	"log"
	"sqlinjection03/internal/handler"
	"sqlinjection03/internal/repository"
	"sqlinjection03/internal/service"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

// NO PROTECTION - SQL Injection via db.Exec() for UPDATE operations
// This test case demonstrates SQL injection in modification queries (different sink point from 01)
// SOURCE: status parameter from query string
// SINK POINT: db.Exec() for UPDATE operation (different from SQLInjection01 which uses db.Query())
func main() {
	// Initialize database connection
	db, err := sql.Open("mysql", "root:password@tcp(127.0.0.1:3306)/testdb?charset=utf8mb4&parseTime=True&loc=Local")
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Initialize repository, service, and controller
	orderRepo := repository.NewOrderRepository(db)
	orderService := service.NewOrderService(orderRepo)
	orderController := handler.NewOrderController(orderService)

	// Setup Gin router
	router := gin.Default()

	// API routes - Single entry point for the vulnerability
	api := router.Group("/api")
	{
		orders := api.Group("/orders")
		{
			// VULNERABLE ENDPOINT - Single source point
			orders.PUT("/update", orderController.UpdateOrder) // SOURCE: status param
		}
	}

	log.Println("Server starting on :8080...")
	log.Println("⚠️  WARNING: This application contains intentional SQL injection vulnerabilities for testing purposes")
	log.Println("⚠️  SINK POINT: db.Exec() for UPDATE operation (different from SQLInjection01)")
	router.Run(":8080")
}
