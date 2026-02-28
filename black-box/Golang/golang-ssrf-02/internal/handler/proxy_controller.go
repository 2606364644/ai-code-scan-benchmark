package handler

import (
	"net/http"
	"ssrf02/internal/model"
	"ssrf02/internal/service"

	"github.com/gin-gonic/gin"
)

// ProxyController handles HTTP requests for proxy operations
type ProxyController struct {
	proxyService *service.ProxyService
}

// NewProxyController creates a new instance of ProxyController
func NewProxyController() *ProxyController {
	return &ProxyController{
		proxyService: service.NewProxyService(),
	}
}

// ProxyRequest handles proxy request
// SOURCE POINT: User input received here
// POST /api/proxy
func (c *ProxyController) ProxyRequest(ctx *gin.Context) {
	var req model.ProxyRequest

	// SOURCE POINT: Bind user input
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request format: " + err.Error(),
		})
		return
	}

	// Set default timeout if not provided
	if req.Timeout == 0 {
		req.Timeout = 10
	}

	// Set default method if not provided
	if req.Method == "" {
		req.Method = "GET"
	}

	// PROPAGATION: User-controlled URL flows to service layer
	resp, err := c.proxyService.ProxyRequest(&req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal server error: " + err.Error(),
		})
		return
	}

	// Return response
	if resp.Success {
		ctx.JSON(http.StatusOK, resp)
	} else {
		ctx.JSON(http.StatusBadRequest, resp)
	}
}
