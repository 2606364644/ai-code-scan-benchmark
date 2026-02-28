package handler

import (
	"commandinjection02/internal/model"
	"commandinjection02/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CompressController handles HTTP requests for compression operations
type CompressController struct {
	compressService *service.CompressService
}

// NewCompressController creates a new instance of CompressController
func NewCompressController() *CompressController {
	return &CompressController{
		compressService: service.NewCompressService(),
	}
}

// CompressFiles handles file compression requests
// SOURCE POINT: User input entry
// POST /api/compress
func (c *CompressController) CompressFiles(ctx *gin.Context) {
	var req model.CompressRequest

	// SOURCE POINT: Bind user input
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request format: " + err.Error(),
		})
		return
	}

	// Set default format if not provided
	if req.Format == "" {
		req.Format = "zip"
	}

	// PROPAGATION: User-controlled paths flow to service
	resp, err := c.compressService.CompressFiles(&req)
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
