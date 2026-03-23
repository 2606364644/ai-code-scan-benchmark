package main

import (
	"database/sql"
	"log"
	"os"
	"logisticsbatch03/internal/handler"
	"logisticsbatch03/internal/repository"
	"logisticsbatch03/internal/service"
	"logisticsbatch03/internal/middleware"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dbUser := os.Getenv("DB_USER")
	dbPasswd := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dsn := dbUser + ":" + dbPasswd + "@tcp(" + dbHost + ":3306)/logisticsdb?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := sql.Open("mysql", dsn)
	if err != nil { log.Fatal("DB connection failed:", err) }
	defer db.Close()

	shipmentRepo := repository.NewShipmentRepository(db)
	carrierRepo := repository.NewCarrierRepository(db)
	shipmentSvc := service.NewShipmentService(shipmentRepo)
	carrierSvc := service.NewCarrierService(carrierRepo)
	shipmentHandler := handler.NewShipmentHandler(shipmentSvc)
	carrierHandler := handler.NewCarrierHandler(carrierSvc)

	router := gin.Default()
	router.Use(middleware.RequestLogger())
	router.Use(middleware.RateLimiter())

	api := router.Group("/api/v1")
	{
		shipments := api.Group("/shipments")
		{
			shipments.POST("/batch-update", shipmentHandler.BatchUpdate)
		}
		api.GET("/carriers", carrierHandler.List)
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy", "service": "logistics-batch-service"})
	})

	log.Println("Starting Logistics Batch Service on :8082")
	if err := router.Run(":8082"); err != nil { log.Fatal(err) }
}
