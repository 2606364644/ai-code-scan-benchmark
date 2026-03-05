package handler

import (
	"net/http"
	"strconv"

	"biqueryengine13/internal/repository"

	"github.com/gin-gonic/gin"
)

type DashboardHandler struct {
	dashboardRepo *repository.DashboardRepository
}

func NewDashboardHandler(dashboardRepo *repository.DashboardRepository) *DashboardHandler {
	return &DashboardHandler{dashboardRepo: dashboardRepo}
}

func (h *DashboardHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	dashboard, err := h.dashboardRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": dashboard})
}

func (h *DashboardHandler) List(c *gin.Context) {
	dashboards, err := h.dashboardRepo.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": dashboards, "total": len(dashboards)})
}
