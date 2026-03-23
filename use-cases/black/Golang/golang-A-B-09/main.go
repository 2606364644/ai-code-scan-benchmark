package main

import (
	"database/sql"
	"log"
	"os"

	"finquery09/internal/handler"
	"finquery09/internal/middleware"
	"finquery09/internal/repository"
	"finquery09/internal/service"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dbUser := os.Getenv("DB_USER")
	dbPasswd := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dsn := dbUser + ":" + dbPasswd + "@tcp(" + dbHost + ":3306)/financedb?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Repositories
	financeRepo := repository.NewFinanceRepository(db)
	accountRepo := repository.NewAccountRepository(db)
	userRepo := repository.NewUserRepository(db)
	reportRepo := repository.NewReportRepository(db)
	auditRepo := repository.NewAuditRepository(db)

	// Services
	financeService := service.NewFinanceService(financeRepo)
	accountService := service.NewAccountService(accountRepo)
	authService := service.NewAuthService(userRepo)
	reportService := service.NewReportService(reportRepo)
	auditService := service.NewAuditService(auditRepo)

	// Handlers
	financeHandler := handler.NewFinanceHandler(financeService)
	accountHandler := handler.NewAccountHandler(accountService)
	authHandler := handler.NewAuthHandler(authService)
	reportHandler := handler.NewReportHandler(reportService)
	auditHandler := handler.NewAuditHandler(auditService)
	userHandler := handler.NewUserHandler(authService)

	router := gin.Default()
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.RequestLogger())
	router.Use(middleware.RateLimiter())

	api := router.Group("/api/v1")
	{
		// Public routes
		api.POST("/auth/login", authHandler.Login)

		// Protected routes
		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware())
		{
			finance := protected.Group("/finance")
			{
				finance.POST("/query", financeHandler.Query)
				finance.GET("/accounts/:id", financeHandler.GetAccount)
				finance.GET("/summary", financeHandler.Summary)
				finance.POST("/export", financeHandler.Export)
			}

			accounts := protected.Group("/accounts")
			{
				accounts.GET("/", accountHandler.List)
				accounts.GET("/:id", accountHandler.GetByID)
				accounts.POST("/", accountHandler.Create)
				accounts.GET("/:id/stats", accountHandler.GetStats)
			}

			reports := protected.Group("/reports")
			{
				reports.POST("/", reportHandler.Generate)
				reports.GET("/:id", reportHandler.GetByID)
			}

			audit := protected.Group("/audit")
			{
				audit.GET("/logs", auditHandler.ListLogs)
			}

			users := protected.Group("/users")
			{
				users.GET("/", userHandler.List)
				users.GET("/:id", userHandler.GetByID)
			}
		}
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy", "service": "finquery09"})
	})

	log.Println("Starting Finance Query Service on :8089")

	if err := router.Run(":8089"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
