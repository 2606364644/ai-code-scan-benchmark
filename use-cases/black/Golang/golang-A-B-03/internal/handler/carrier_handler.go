package handler

import (
	"net/http"
	"logisticsbatch03/internal/service"
	"github.com/gin-gonic/gin"
)

type CarrierHandler struct { svc *service.CarrierService }

func NewCarrierHandler(svc *service.CarrierService) *CarrierHandler { return &CarrierHandler{svc: svc} }

func (h *CarrierHandler) List(c *gin.Context) {
	carriers, err := h.svc.ListAll()
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusOK, gin.H{"success": true, "data": carriers})
}
