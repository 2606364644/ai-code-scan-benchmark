package main

import (
	"log"
	"ssrf01/internal/handler"
	"ssrf01/internal/service"
	"ssrf01/internal/util"

	"github.com/gin-gonic/gin"
)

// NO PROTECTION - Direct SSRF vulnerability
// This test case demonstrates a basic SSRF vulnerability without any URL validation
func main() {
	// Initialize components
	fetcher := util.NewFetcher()
	crawlerService := service.NewCrawlerService(fetcher)
	crawlerController := handler.NewCrawlerController(crawlerService)

	// Setup Gin router
	router := gin.Default()

	// API routes - Single entry point for SSRF vulnerability
	api := router.Group("/api")
	{
		crawler := api.Group("/crawler")
		{
			// Single vulnerable endpoint - no URL validation
			crawler.POST("/fetch", crawlerController.FetchURL) // SOURCE: url in JSON body
		}
	}

	log.Println("Server starting on :8082...")
	log.Println("WARNING: This application contains intentional SSRF vulnerability for testing purposes")
	router.Run(":8082")
}
