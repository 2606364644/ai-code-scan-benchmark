package handler

import (
	"net/http"
	"pathtraversal02/internal/model"
	"pathtraversal02/internal/service"

	"github.com/gin-gonic/gin"
)

// ConfigController handles HTTP requests for configuration operations
type ConfigController struct {
	configService *service.ConfigService
}

// NewConfigController creates a new instance of ConfigController
func NewConfigController() *ConfigController {
	return &ConfigController{
		configService: service.NewConfigService(),
	}
}

// ReadConfig handles configuration file read requests
// SOURCE POINT: User input for config name
// POST /api/config/read
func (c *ConfigController) ReadConfig(ctx *gin.Context) {
	var req model.ConfigReadRequest

	// SOURCE POINT: Bind user input
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request format: " + err.Error(),
		})
		return
	}

	// PROPAGATION: User-controlled config name flows to service
	resp, err := c.configService.ReadConfig(&req)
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
