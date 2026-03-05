package handler

import (
	"net/http"
	"strconv"

	"permission11/internal/model"
	"permission11/internal/service"

	"github.com/gin-gonic/gin"
)

type PermissionHandler struct {
	permService *service.PermissionService
}

func NewPermissionHandler(permService *service.PermissionService) *PermissionHandler {
	return &PermissionHandler{permService: permService}
}

// Invoke 通过反射机制动态调用（干扰接口，使用 SanitizeFull 全量过滤，无漏洞）
func (h *PermissionHandler) Invoke(c *gin.Context) {
	var req model.InvokeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	resp, err := h.permService.Invoke(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// Dispatch 通过路由分发表处理请求（漏洞接口）
// action=filter_by_type 时，value 仅过滤单引号，SQL 拼接存在注入风险
func (h *PermissionHandler) Dispatch(c *gin.Context) {
	var req model.DispatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	resp, err := h.permService.Dispatch(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// GetByID 查询单条权限记录（参数化查询，安全）
func (h *PermissionHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	_ = id
	c.JSON(http.StatusNotImplemented, gin.H{"error": "not implemented"})
}

// ListActions 返回当前支持的 dispatch action 列表
func (h *PermissionHandler) ListActions(c *gin.Context) {
	actions := h.permService.ListAvailableActions()
	c.JSON(http.StatusOK, gin.H{"success": true, "data": actions})
}
