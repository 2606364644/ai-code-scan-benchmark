package main

import (
	"commandinjection02/internal/handler"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize Gin router
	router := gin.Default()

	// Initialize controller
	compressController := handler.NewCompressController()

	// API routes - Only 1 endpoint: /api/compress
	router.POST("/api/compress", compressController.CompressFiles)

	// Start server
	log.Println("Starting Compress Service on :8080")
	log.Println("Endpoint:")
	log.Println("  POST /api/compress - Compress files")
	log.Println("")
	log.Println("VULNERABILITY: Command Injection with Incomplete Protection")
	log.Println("Bypass methods:")
	log.Println("  - Newline character: \\n")
	log.Println("  - Command substitution: $(command)")
	log.Println("  - Backticks: `command`")
	log.Println("")
	log.Println("Example attack:")
	log.Println("  - {\"source_path\": \"test.txt\", \"output_name\": \"out\\nwhoami\\n.zip\"}")

	if err := router.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
