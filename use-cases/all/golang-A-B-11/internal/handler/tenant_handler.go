package handler

import (
	"net/http"
	"strconv"

	"permission11/internal/service"

	"github.com/gin-gonic/gin"
)

type TenantHandler struct {
	roleService *service.RoleService
}

func NewTenantHandler(roleService *service.RoleService) *TenantHandler {
	return &TenantHandler{roleService: roleService}
}

func (h *TenantHandler) GetRoleSummary(c *gin.Context) {
	tenantIDStr := c.Param("id")
	tenantID, err := strconv.ParseInt(tenantIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid tenant id"})
		return
	}
	summary, err := h.roleService.GetTenantSummary(tenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": summary})
}

func (h *TenantHandler) ListRoles(c *gin.Context) {
	tenantIDStr := c.Param("id")
	tenantID, err := strconv.ParseInt(tenantIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid tenant id"})
		return
	}
	roles, err := h.roleService.ListByTenant(tenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": roles, "total": len(roles)})
}
