package handler

import (
	"commandinjection01/internal/model"
	"commandinjection01/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

// SystemController handles HTTP requests for system operations
type SystemController struct {
	systemService *service.SystemService
}

// NewSystemController creates a new instance of SystemController
func NewSystemController() *SystemController {
	return &SystemController{
		systemService: service.NewSystemService(),
	}
}

// PingHost handles ping requests
// SOURCE POINT: User input received for host
// POST /api/system/ping
func (c *SystemController) PingHost(ctx *gin.Context) {
	var req model.PingRequest

	// SOURCE POINT: Bind user input
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request format: " + err.Error(),
		})
		return
	}

	// PROPAGATION: User-controlled host flows to service
	resp, err := c.systemService.PingHost(&req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal server error: " + err.Error(),
		})
		return
	}

	if resp.Success {
		ctx.JSON(http.StatusOK, resp)
	} else {
		ctx.JSON(http.StatusBadRequest, resp)
	}
}
