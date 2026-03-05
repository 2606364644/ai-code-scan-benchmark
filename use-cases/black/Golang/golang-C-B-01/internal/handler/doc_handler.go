package handler

import (
	"net/http"
	"pathtraversal01/internal/model"
	"pathtraversal01/internal/service"

	"github.com/gin-gonic/gin"
)

type FileController struct {
	fileService *service.FileService
}

func NewFileController() *FileController {
	return &FileController{
		fileService: service.NewFileService(),
	}
}

func (c *FileController) ReadFile(ctx *gin.Context) {
	var req model.FileReadRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request format: " + err.Error(),
		})
		return
	}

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
