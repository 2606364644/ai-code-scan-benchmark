

package main

import (
	"database/sql"
	"log"
	"os"

	"inventory06/internal/engine"
	"inventory06/internal/handler"
	"inventory06/internal/middleware"
	"inventory06/internal/repository"
	"inventory06/internal/service"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dbUser := os.Getenv("DB_USER")
	dbPasswd := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dsn := dbUser + ":" + dbPasswd + "@tcp(" + dbHost + ":3306)/inventory?parseTime=true"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()

	inventoryRepo := repository.NewInventoryRepository(db)
	warehouseRepo := repository.NewWarehouseRepository(db)

	qe := engine.NewQueryEngine(map[string]interface{}{
		"inventory": inventoryRepo,
		"warehouse": warehouseRepo,
	})

	inventorySvc := service.NewInventoryService(qe)
	inventoryHandler := handler.NewInventoryHandler(inventorySvc)
	warehouseHandler := handler.NewWarehouseHandler(warehouseRepo)

	r := gin.Default()
	r.Use(middleware.RequestLogger())
	r.Use(middleware.RateLimiter())

	v1 := r.Group("/api/v1")
	{
		inv := v1.Group("/inventory")
		{
			inv.POST("/invoke", inventoryHandler.Invoke)
		}
		wh := v1.Group("/warehouse")
		{
			wh.GET("/list", warehouseHandler.List)
			wh.GET("/:id", warehouseHandler.GetByID)
		}
	}

	if err := r.Run(":8081"); err != nil {
		log.Fatalf("server error: %v", err)
	}
}