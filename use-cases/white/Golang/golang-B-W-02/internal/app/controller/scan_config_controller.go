package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-rce-2/internal/app/model"
	"github.com/example/golang-rce-2/internal/app/service"
)

type ScanConfigController struct {
	svc *service.ScanConfigService
}

func NewScanConfigController(svc *service.ScanConfigService) *ScanConfigController {
	return &ScanConfigController{svc: svc}
}

func (c *ScanConfigController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/scan/configs", c.CreateConfig)
	r.GET("/scan/configs", c.ListConfigs)
	r.GET("/scan/configs/:id", c.GetConfig)
	r.PUT("/scan/configs/:id", c.UpdateConfig)
	r.DELETE("/scan/configs/:id", c.DeleteConfig)
}

func (c *ScanConfigController) CreateConfig(ctx *gin.Context) {
	var req model.CreateScanConfigRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.AnalysisResponse{Code: 400, Message: err.Error()})
		return
	}

	cfg, err := c.svc.CreateConfig(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.AnalysisResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.AnalysisResponse{Code: 200, Message: "扫描配置创建成功", Data: cfg})
}

func (c *ScanConfigController) ListConfigs(ctx *gin.Context) {
	tenantID := ctx.Query("tenant_id")
	if tenantID == "" {
		ctx.JSON(http.StatusBadRequest, model.AnalysisResponse{Code: 400, Message: "tenant_id 不能为空"})
		return
	}

	cfgs, err := c.svc.ListConfigs(tenantID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.AnalysisResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.AnalysisResponse{Code: 200, Message: "ok", Data: cfgs})
}

func (c *ScanConfigController) GetConfig(ctx *gin.Context) {
	id, err := parseScanConfigIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.AnalysisResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	cfg, err := c.svc.GetConfig(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, model.AnalysisResponse{Code: 404, Message: "扫描配置不存在"})
		return
	}
	ctx.JSON(http.StatusOK, model.AnalysisResponse{Code: 200, Message: "ok", Data: cfg})
}

func (c *ScanConfigController) UpdateConfig(ctx *gin.Context) {
	id, err := parseScanConfigIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.AnalysisResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	var req model.CreateScanConfigRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.AnalysisResponse{Code: 400, Message: err.Error()})
		return
	}

	cfg, err := c.svc.UpdateConfig(id, &req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.AnalysisResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.AnalysisResponse{Code: 200, Message: "扫描配置更新成功", Data: cfg})
}

func (c *ScanConfigController) DeleteConfig(ctx *gin.Context) {
	id, err := parseScanConfigIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.AnalysisResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	if err := c.svc.DeleteConfig(id); err != nil {
		ctx.JSON(http.StatusBadRequest, model.AnalysisResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.AnalysisResponse{Code: 200, Message: "删除成功"})
}

func parseScanConfigIDParam(ctx *gin.Context) (uint, error) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}
