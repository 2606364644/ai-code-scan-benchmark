package main

import (
	"database/sql"
	"log"
	"os"

	"crmcontact01/internal/handler"
	"crmcontact01/internal/middleware"
	"crmcontact01/internal/repository"
	"crmcontact01/internal/service"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dbUser := os.Getenv("DB_USER")
	dbPasswd := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dsn := dbUser + ":" + dbPasswd + "@tcp(" + dbHost + ":3306)/crmdb?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := sql.Open("mysql", dsn)
	if err != nil { log.Fatal("Failed to connect to database:", err) }
	defer db.Close()

	contactRepo  := repository.NewContactRepository(db)
	tagRepo      := repository.NewTagRepository(db)
	notesRepo    := repository.NewNotesRepository(db)
	reportRepo   := repository.NewReportRepository(db)
	userRepo     := repository.NewUserRepository(db)

	contactService := service.NewContactService(contactRepo)
	tagService     := service.NewTagService(tagRepo)
	notesService   := service.NewNotesService(notesRepo)
	reportService  := service.NewReportService(reportRepo)
	authService    := service.NewAuthService(userRepo)

	contactHandler := handler.NewContactHandler(contactService)
	tagHandler     := handler.NewTagHandler(tagService)
	notesHandler   := handler.NewNotesHandler(notesService)
	reportHandler  := handler.NewReportHandler(reportService)
	authHandler    := handler.NewAuthHandler(authService)

	router := gin.Default()
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.RequestLogger())
	router.Use(middleware.RateLimiter())

	auth := router.Group("/api/v1/auth")
	{
		auth.POST("/login", authHandler.Login)
		auth.POST("/refresh", authHandler.RefreshToken)
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy", "service": "crm-contact-service", "version": "2.0.0"})
	})

	api := router.Group("/api/v1")
	api.Use(middleware.AuthMiddleware())
	{

		api.GET("/auth/me", authHandler.Me)

		contacts := api.Group("/contacts")
		{
			contacts.POST("/search", contactHandler.Search)
			contacts.GET("/stats", contactHandler.Stats)
			contacts.GET("/export", contactHandler.Export)
			contacts.POST("/batch", contactHandler.BatchCreate)
			contacts.GET("/:id", contactHandler.GetByID)
			contacts.POST("/", contactHandler.Create)
			contacts.PUT("/:id", contactHandler.Update)
			contacts.DELETE("/:id", contactHandler.Delete)
		}

		tags := api.Group("/tags")
		{
			tags.GET("/", tagHandler.List)
			tags.POST("/", tagHandler.Create)
			tags.GET("/:id", tagHandler.GetByID)
			tags.PUT("/:id", tagHandler.Update)
			tags.DELETE("/:id", tagHandler.Delete)
			tags.POST("/assign", tagHandler.Assign)
		}

		notes := api.Group("/notes")
		{
			notes.GET("/:contact_id", notesHandler.GetNotes)
			notes.POST("/", notesHandler.AddNote)
			notes.PUT("/:id", notesHandler.UpdateNote)
			notes.DELETE("/:id", notesHandler.DeleteNote)
		}

		reports := api.Group("/reports")
		{
			reports.POST("/generate", reportHandler.Generate)
			reports.GET("/activity", reportHandler.RecentActivity)
			reports.GET("/by-company", reportHandler.ByCompany)
		}
	}

	log.Println("Starting CRM Contact Service on :8080")
if err := router.Run(":8080"); err != nil { log.Fatal("Failed to start server:", err) }
}
