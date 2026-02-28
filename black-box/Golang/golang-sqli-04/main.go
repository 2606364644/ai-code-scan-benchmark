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

// INCOMPLETE PROTECTION - SQL Injection via db.Exec() with flawed regex validation
// This test case demonstrates SQL injection despite having regex-based input validation
// PROTECTION APPROACH: Regex pattern matching (different from SQLInjection02's keyword blacklist)
// PROTECTION WEAKNESSES:
// 1. Regex patterns are case-sensitive (bypass with uppercase SQL keywords)
// 2. Regex only validates format, not semantic safety (e.g. numeric ID check passes "1 OR 1=1")
// 3. Field name regex allows injection via unescaped special chars in values
// 4. Condition regex anchored incorrectly - partial match allows suffix injection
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

	// API routes
	api := router.Group("/api")
	{
		orders := api.Group("/orders")
		{
			orders.PUT("/update", orderController.UpdateOrder)         // PARTIAL: regex on order_id only
			orders.DELETE("/delete", orderController.DeleteOrder)      // PARTIAL: regex rejects obvious patterns but bypassable
			orders.DELETE("/multiple", orderController.DeleteMultiple) // PARTIAL: regex format check bypassable
			orders.POST("/create", orderController.CreateOrder)        // PARTIAL: field-level regex, values unchecked
		}
	}

	log.Println("Server starting on :8080...")
	log.Println("WARNING: This application contains intentional SQL injection vulnerabilities for testing purposes")
	log.Println("PROTECTION: Has regex-based validation but INCOMPLETE and BYPASSABLE")
	log.Println("Common bypasses:")
	log.Println("  - Uppercase SQL keywords bypass case-sensitive regex")
	log.Println("  - Numeric-format regex passes '1 OR 1=1'")
	log.Println("  - Condition regex only anchors start, not end")
	router.Run(":8080")
}
