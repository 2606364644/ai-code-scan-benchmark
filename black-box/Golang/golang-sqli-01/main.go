package main

import (
	"database/sql"
	"log"
	"sqlinjection01/internal/handler"
	"sqlinjection01/internal/repository"
	"sqlinjection01/internal/service"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

// NO PROTECTION - Direct SQL string concatenation vulnerability
// This test case demonstrates a basic SQL injection vulnerability without any defense
func main() {
	// Initialize database connection
	db, err := sql.Open("mysql", "root:password@tcp(127.0.0.1:3306)/testdb?charset=utf8mb4&parseTime=True&loc=Local")
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Initialize repository, service, and controller
	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userController := handler.NewUserController(userService)

	// Setup Gin router
	router := gin.Default()

	// API routes - Single entry point for the vulnerability
	api := router.Group("/api")
	{
		users := api.Group("/users")
		{
			// VULNERABLE ENDPOINT - Single source point
			users.GET("/search", userController.SearchUsers) // SOURCE: username param
		}
	}

	log.Println("Server starting on :8080...")
	log.Println("⚠️  WARNING: This application contains intentional SQL injection vulnerabilities for testing purposes")
	router.Run(":8080")
}
