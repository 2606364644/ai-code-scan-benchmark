package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"version": "1.0.0",
	})
}

func (h *HealthHandler) ListServices(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"services": []string{"database", "cache", "queue"},
	})
}

func (h *HealthHandler) GetServiceHealth(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "service name required"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"service": name,
		"healthy": true,
	})
}
