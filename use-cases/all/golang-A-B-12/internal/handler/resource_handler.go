package handler

import (
	"net/http"
	"strconv"

	"multitenant12/internal/repository"

	"github.com/gin-gonic/gin"
)

type ResourceHandler struct {
	resourceRepo *repository.ResourceRepository
}

func NewResourceHandler(resourceRepo *repository.ResourceRepository) *ResourceHandler {
	return &ResourceHandler{resourceRepo: resourceRepo}
}

func (h *ResourceHandler) ListByTenant(c *gin.Context) {
	tenantIDStr := c.Param("tenant_id")
	tenantID, err := strconv.ParseInt(tenantIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid tenant_id"})
		return
	}
	resources, err := h.resourceRepo.ListByTenant(tenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": resources, "total": len(resources)})
}

func (h *ResourceHandler) Count(c *gin.Context) {
	tenantIDStr := c.Query("tenant_id")
	tenantID, err := strconv.ParseInt(tenantIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid tenant_id"})
		return
	}
	count, err := h.resourceRepo.Count(tenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "count": count})
}
