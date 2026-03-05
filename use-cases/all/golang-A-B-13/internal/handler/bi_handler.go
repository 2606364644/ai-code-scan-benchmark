package handler

import (
	"net/http"
	"strconv"

	"biqueryengine13/internal/model"
	"biqueryengine13/internal/service"

	"github.com/gin-gonic/gin"
)

type BIHandler struct {
	biService *service.BIService
}

func NewBIHandler(biService *service.BIService) *BIHandler {
	return &BIHandler{biService: biService}
}

func (h *BIHandler) Invoke(c *gin.Context) {
	var req model.InvokeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	resp, err := h.biService.Invoke(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *BIHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	_, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	c.JSON(http.StatusNotImplemented, gin.H{"error": "not implemented"})
}
