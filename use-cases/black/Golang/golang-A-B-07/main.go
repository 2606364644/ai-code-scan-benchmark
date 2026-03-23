

package main

import (
	"database/sql"
	"log"
	"os"

	"cmstag07/internal/handler"
	"cmstag07/internal/middleware"
	"cmstag07/internal/repository"
	"cmstag07/internal/service"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dbUser := os.Getenv("DB_USER")
	dbPasswd := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dsn := dbUser + ":" + dbPasswd + "@tcp(" + dbHost + ":3306)/cms?parseTime=true"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()

	articleRepo := repository.NewArticleRepository(db)
	tagRepo := repository.NewTagRepository(db)
	exportRepo := repository.NewExportRepository(db)

	articleSvc := service.NewArticleService(articleRepo)
	tagSvc := service.NewTagService(tagRepo, articleRepo)
	exportSvc := service.NewExportService(exportRepo, articleRepo)

	articleHandler := handler.NewArticleHandler(articleSvc)
	tagHandler := handler.NewTagHandler(tagSvc)
	exportHandler := handler.NewExportHandler(exportSvc)

	r := gin.Default()
	r.Use(middleware.Recovery())
	r.Use(middleware.RequestLogger())
	r.Use(middleware.RateLimiter())
	r.Use(middleware.ContentTypeJSON())

	v1 := r.Group("/api/v1")

	cms := v1.Group("/cms")
	{

		cms.POST("/articles", articleHandler.QueryArticles)
		cms.GET("/articles/:id", articleHandler.GetArticle)
		cms.POST("/articles/create", articleHandler.CreateArticle)
		cms.POST("/articles/:id/publish", articleHandler.PublishArticle)
	}

	tags := v1.Group("/tags")
	{
		tags.GET("/list", tagHandler.List)
		tags.GET("/:id", tagHandler.GetByID)
		tags.GET("/:id/tree", tagHandler.GetTree)
		tags.GET("/:id/stats", tagHandler.GetWithStats)
		tags.GET("/category", tagHandler.GetByCategory)
		tags.POST("/create", tagHandler.CreateTag)
	}

	export := v1.Group("/export")
	{
		export.POST("/tasks", exportHandler.CreateTask)
		export.GET("/tasks/:id", exportHandler.GetTask)
		export.GET("/tasks", exportHandler.ListTasks)
	}

	if err := r.Run(":8082"); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
