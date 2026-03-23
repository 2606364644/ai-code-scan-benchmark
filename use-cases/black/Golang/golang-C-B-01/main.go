package main

import (
	"database/sql"
	"log"
	"os"
	"doccontact01/internal/handler"
	"doccontact01/internal/repository"
	"doccontact01/internal/service"
	"doccontact01/internal/middleware"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dbUser := os.Getenv("DB_USER")
	dbPasswd := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dsn := dbUser + ":" + dbPasswd + "@tcp(" + dbHost + ":3306)/docdb?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := sql.Open("mysql", dsn)
	if err != nil { log.Fatal("Failed to connect to database:", err) }
	defer db.Close()

	contactRepo := repository.NewContactRepository(db)
	tagRepo := repository.NewTagRepository(db)
	contactService := service.NewContactService(contactRepo)
	tagService := service.NewTagService(tagRepo)
	contactHandler := handler.NewContactHandler(contactService)
	tagHandler := handler.NewTagHandler(tagService)
	notesHandler := handler.NewNotesHandler()

	router := gin.Default()
	router.Use(middleware.RequestLogger())
	router.Use(middleware.RateLimiter())

	api := router.Group("/api/v1")
	{
		contacts := api.Group("/contacts")
		{
			contacts.POST("/search", contactHandler.Search)
			contacts.GET("/:id", contactHandler.GetByID)
			contacts.POST("/", contactHandler.Create)
			contacts.PUT("/:id", contactHandler.Update)
		}
		tags := api.Group("/tags")
		{
			tags.GET("/", tagHandler.List)
			tags.POST("/assign", tagHandler.Assign)
		}
		notes := api.Group("/notes")
		{
			notes.GET("/:contact_id", notesHandler.GetNotes)
			notes.POST("/", notesHandler.AddNote)
		}
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy", "service": "doc-contact-service"})
	})

	log.Println("Starting DOC Contact Service on :8080")
if err := router.Run(":8080"); err != nil { log.Fatal("Failed to start server:", err) }
)
