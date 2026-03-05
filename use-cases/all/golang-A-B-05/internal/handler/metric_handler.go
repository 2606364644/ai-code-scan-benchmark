package handler

import (
	"net/http"

	"analytics05/internal/repository"

	"github.com/gin-gonic/gin"
)

type MetricHandler struct {
	repo *repository.MetricRepository
}

func NewMetricHandler(repo *repository.MetricRepository) *MetricHandler {
	return &MetricHandler{repo: repo}
}

func (h *MetricHandler) ListMetrics(c *gin.Context) {
	defs, err := h.repo.ListAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"metrics": defs})
}

func (h *MetricHandler) GetDefinition(c *gin.Context) {
	name := c.Param("name")
	def, err := h.repo.GetDefinition(name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "metric not found"})
		return
	}
	c.JSON(http.StatusOK, def)
}