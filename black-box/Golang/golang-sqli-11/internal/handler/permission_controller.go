package handler

import (
	"net/http"
	"sqlinjection11/internal/model"
	"sqlinjection11/internal/service"

	"github.com/gin-gonic/gin"
)

type PermissionController struct {
	permService *service.PermissionService
}

func NewPermissionController(permService *service.PermissionService) *PermissionController {
	return &PermissionController{permService: permService}
}

// CheckPermission handles GET /api/permissions/check
// SOURCE: resource_type and user_id query parameters - no validation performed
func (pc *PermissionController) CheckPermission(c *gin.Context) {
	var req model.PermissionCheckRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// NO VALIDATION - resource_type passed directly, will be embedded in JOIN clause
	perms, err := pc.permService.CheckPermission(req.ResourceType, req.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":          perms,
		"resource_type": req.ResourceType,
		"user_id":       req.UserID,
	})
}
