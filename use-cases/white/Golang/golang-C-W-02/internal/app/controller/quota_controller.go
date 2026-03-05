package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-path-traversal-2/internal/app/model"
	"github.com/example/golang-path-traversal-2/internal/app/service"
)

type QuotaController struct {
	svc *service.StorageQuotaService
}

func NewQuotaController(svc *service.StorageQuotaService) *QuotaController {
	return &QuotaController{svc: svc}
}

func (c *QuotaController) RegisterRoutes(r *gin.RouterGroup) {
	r.GET("/storage/quota", c.GetQuota)
	r.POST("/storage/quota/reset", c.ResetQuota)
}

func (c *QuotaController) GetQuota(ctx *gin.Context) {
	tenantID := ctx.Query("tenant_id")
	if tenantID == "" {
		ctx.JSON(http.StatusBadRequest, model.UploadResponse{Code: 400, Message: "tenant_id 不能为空"})
		return
	}

	quota, err := c.svc.GetQuota(tenantID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.UploadResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.UploadResponse{Code: 200, Message: "ok", Data: quota})
}

func (c *QuotaController) ResetQuota(ctx *gin.Context) {
	tenantID := ctx.Query("tenant_id")
	if tenantID == "" {
		ctx.JSON(http.StatusBadRequest, model.UploadResponse{Code: 400, Message: "tenant_id 不能为空"})
		return
	}

	quota, err := c.svc.GetQuota(tenantID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.UploadResponse{Code: 500, Message: err.Error()})
		return
	}

	if err := c.svc.Release(tenantID, quota.UsedBytes); err != nil {
		ctx.JSON(http.StatusInternalServerError, model.UploadResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.UploadResponse{Code: 200, Message: "配额已重置"})
}
