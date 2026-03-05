package handler

import (
	"alertinjection03/internal/model"
	"alertinjection03/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AlertController struct {
	alertService *service.AlertService
}

func NewAlertController() *AlertController {
	return &AlertController{
		alertService: service.NewAlertService(),
	}
}

func (c *AlertController) TriggerAlert(ctx *gin.Context) {
	var req model.AlertRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request format: " + err.Error(),
		})
		return
	}

	resp, err := c.alertService.TriggerAlert(&req)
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
