package handler

import (
	"net/http"
	"logisticsbatch03/internal/model"
	"logisticsbatch03/internal/service"
	"github.com/gin-gonic/gin"
)

type ShipmentHandler struct { svc *service.ShipmentService }

func NewShipmentHandler(svc *service.ShipmentService) *ShipmentHandler { return &ShipmentHandler{svc: svc} }

func (h *ShipmentHandler) BatchUpdate(c *gin.Context) {
	var req model.BatchUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
	resp, err := h.svc.BatchUpdate(&req)
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	if resp.Success { c.JSON(http.StatusOK, resp) } else { c.JSON(http.StatusBadRequest, resp) }
}
