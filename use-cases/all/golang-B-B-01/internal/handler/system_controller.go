package handler

import (
	"commandinjection01/internal/model"
	"commandinjection01/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type SystemController struct {
	systemService *service.SystemService
}

func NewSystemController() *SystemController {
	return &SystemController{
		systemService: service.NewSystemService(),
	}
}

func (c *SystemController) PingHost(ctx *gin.Context) {
	var req model.PingRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request format: " + err.Error(),
		})
		return
	}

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

func (c *SystemController) RunDiagnostic(ctx *gin.Context) {
	var req model.DiagnosticRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request format: " + err.Error(),
		})
		return
	}

	resp, err := c.systemService.RunDiagnostic(&req)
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
