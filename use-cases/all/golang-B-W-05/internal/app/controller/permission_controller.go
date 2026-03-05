package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-rce-5/internal/app/model"
	"github.com/example/golang-rce-5/internal/app/service"
)

type PermissionController struct {
	permSvc     *service.PermissionService
	processorSvc *service.ProcessorService
}

func NewPermissionController(permSvc *service.PermissionService, processorSvc *service.ProcessorService) *PermissionController {
	return &PermissionController{permSvc: permSvc, processorSvc: processorSvc}
}

func (c *PermissionController) RegisterRoutes(r *gin.RouterGroup) {
	r.GET("/docs/permissions/:role", c.GetAllowedOps)
	r.POST("/docs/process", c.ProcessDocument)
}

func (c *PermissionController) GetAllowedOps(ctx *gin.Context) {
	role := ctx.Param("role")
	ops := c.permSvc.GetAllowedOperations(role)
	ctx.JSON(http.StatusOK, model.ArchiveResponse{Code: 200, Message: "ok", Data: ops})
}

func (c *PermissionController) ProcessDocument(ctx *gin.Context) {
	var req model.ProcessDocumentRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.ArchiveResponse{Code: 400, Message: err.Error()})
		return
	}

	if err := c.processorSvc.Process(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.ArchiveResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.ArchiveResponse{Code: 200, Message: "文档处理完成"})
}
