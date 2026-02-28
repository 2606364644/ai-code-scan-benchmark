package handler

import (
	"net/http"
	"sqlinjection12/internal/model"
	"sqlinjection12/internal/service"

	"github.com/gin-gonic/gin"
)

type PermissionController struct {
	permService *service.PermissionService
}

func NewPermissionController(permService *service.PermissionService) *PermissionController {
	return &PermissionController{permService: permService}
}

// CheckPermission handles GET /api/permissions/check
// SOURCE: resource_id, user_id, extra_condition query parameters
func (pc *PermissionController) CheckPermission(c *gin.Context) {
	var req model.PermissionCheckRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Parameters forwarded to service where asymmetric validation occurs
	perms, err := pc.permService.CheckPermission(req.ResourceID, req.UserID, req.ExtraCondition)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":            perms,
		"resource_id":     req.ResourceID,
		"user_id":         req.UserID,
		"extra_condition": req.ExtraCondition,
	})
}
