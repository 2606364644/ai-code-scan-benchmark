package main

import (
	"database/sql"
	"log"
	"sqlinjection04/internal/handler"
	"sqlinjection04/internal/repository"
	"sqlinjection04/internal/service"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

// INCOMPLETE PROTECTION - SQL Injection via db.Exec() with insufficient filtering
// This test case demonstrates SQL injection despite having some basic protection
// PROTECTION WEAKNESSES:
// 1. Only filters lowercase keywords (can bypass with uppercase)
// 2. Only removes some special chars (missing many others)
// 3. Only validates some parameters (others are unchecked)
// 4. Uses regex that only checks partial strings
// 5. Whitelist validation incomplete (doesn't validate values)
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

	// API routes - Single entry point with incomplete protection
	api := router.Group("/api")
	{
		orders := api.Group("/orders")
		{
			// VULNERABLE ENDPOINT - Single source point
			// Still vulnerable despite having partial validation
			orders.PUT("/update", orderController.UpdateOrder) // PARTIAL: Only validates condition
		}
	}

	log.Println("Server starting on :8080...")
	log.Println("⚠️  WARNING: This application contains intentional SQL injection vulnerabilities for testing purposes")
	log.Println("⚠️  PROTECTION: Has basic filtering but INCOMPLETE and BYPASSABLE")
	log.Println("⚠️  Common bypasses:")
	log.Println("    - Uppercase keywords: SELECT instead of select")
	log.Println("    - SQL comments: SEL/**/ECT")
	log.Println("    - Alternative syntax: 1 LIKE 1 instead of 1=1")
	log.Println("    - Unvalidated parameters: field names, OrderID, etc.")
	router.Run(":8080")
}
