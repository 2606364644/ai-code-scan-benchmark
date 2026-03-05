package handler

import (
	"commandinjection02/internal/model"
	"commandinjection02/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CompressController struct {
	compressService *service.CompressService
}

func NewCompressController() *CompressController {
	return &CompressController{
		compressService: service.NewCompressService(),
	}
}

func (c *CompressController) CompressFiles(ctx *gin.Context) {
	var req model.CompressRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request format: " + err.Error(),
		})
		return
	}

	if req.Format == "" {
		req.Format = "zip"
	}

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

func (c *CompressController) RunFileTask(ctx *gin.Context) {
	var req model.FileTaskRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request format: " + err.Error(),
		})
		return
	}

	resp, err := c.compressService.RunFileTask(&req)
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
