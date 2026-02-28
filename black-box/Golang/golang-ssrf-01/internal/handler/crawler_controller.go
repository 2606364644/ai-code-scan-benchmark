package handler

import (
	"net/http"
	"ssrf01/internal/model"
	"ssrf01/internal/service"

	"github.com/gin-gonic/gin"
)

// CrawlerController handles HTTP requests for web crawling operations
// ENTRY POINT: This is where user-provided URLs enter the system
type CrawlerController struct {
	crawlerService *service.CrawlerService
}

func NewCrawlerController(crawlerService *service.CrawlerService) *CrawlerController {
	return &CrawlerController{
		crawlerService: crawlerService,
	}
}

// FetchURL fetches content from a user-provided URL
// SOURCE POINT - Receives url from JSON body without validation
// NO VALIDATION: URL is passed directly to service layer
func (cc *CrawlerController) FetchURL(c *gin.Context) {
	var req model.FetchRequest

	// Bind JSON body - NO URL validation
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set default method if not provided
	if req.Method == "" {
		req.Method = "GET"
	}

	// Set default timeout
	if req.Timeout == 0 {
		req.Timeout = 30
	}

	// Pass unsanitized URL to service layer
	response, err := cc.crawlerService.FetchURL(req.URL, req.Method, req.Headers, req.Timeout)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}
