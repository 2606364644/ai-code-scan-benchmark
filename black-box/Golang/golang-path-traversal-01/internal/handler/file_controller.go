package handler

import (
	"net/http"
	"pathtraversal01/internal/model"
	"pathtraversal01/internal/service"

	"github.com/gin-gonic/gin"
)

// FileController handles HTTP requests for file operations
type FileController struct {
	fileService *service.FileService
}

// NewFileController creates a new instance of FileController
func NewFileController() *FileController {
	return &FileController{
		fileService: service.NewFileService(),
	}
}

// ReadFile handles file read requests
// SOURCE POINT: User input for file path
// POST /api/files/read
func (c *FileController) ReadFile(ctx *gin.Context) {
	var req model.FileReadRequest

	// SOURCE POINT: Bind user input
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request format: " + err.Error(),
		})
		return
	}

	// PROPAGATION: User-controlled path flows to service
	resp, err := c.fileService.ReadFile(&req)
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
