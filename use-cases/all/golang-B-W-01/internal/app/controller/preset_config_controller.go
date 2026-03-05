package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-rce-1/internal/app/model"
	"github.com/example/golang-rce-1/internal/app/service"
)

type PresetConfigController struct {
	svc *service.PresetConfigService
}

func NewPresetConfigController(svc *service.PresetConfigService) *PresetConfigController {
	return &PresetConfigController{svc: svc}
}

func (c *PresetConfigController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/presets", c.CreatePreset)
	r.GET("/presets", c.ListPresets)
	r.GET("/presets/:id", c.GetPreset)
	r.PUT("/presets/:id", c.UpdatePreset)
	r.DELETE("/presets/:id", c.DeletePreset)
}

func (c *PresetConfigController) CreatePreset(ctx *gin.Context) {
	var req model.CreatePresetRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.PresetResponse{Code: 400, Message: err.Error()})
		return
	}

	preset, err := c.svc.CreatePreset(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.PresetResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.PresetResponse{Code: 200, Message: "预设创建成功", Data: preset})
}

func (c *PresetConfigController) ListPresets(ctx *gin.Context) {
	tenantID := ctx.Query("tenant_id")
	if tenantID == "" {
		ctx.JSON(http.StatusBadRequest, model.PresetResponse{Code: 400, Message: "tenant_id 不能为空"})
		return
	}

	limitStr := ctx.DefaultQuery("limit", "20")
	offsetStr := ctx.DefaultQuery("offset", "0")
	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	presets, err := c.svc.ListPresets(tenantID, limit, offset)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.PresetResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.PresetResponse{Code: 200, Message: "ok", Data: presets})
}

func (c *PresetConfigController) GetPreset(ctx *gin.Context) {
	id, err := parsePresetIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.PresetResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	preset, err := c.svc.GetPreset(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, model.PresetResponse{Code: 404, Message: "预设不存在"})
		return
	}
	ctx.JSON(http.StatusOK, model.PresetResponse{Code: 200, Message: "ok", Data: preset})
}

func (c *PresetConfigController) UpdatePreset(ctx *gin.Context) {
	id, err := parsePresetIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.PresetResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	var req model.UpdatePresetRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.PresetResponse{Code: 400, Message: err.Error()})
		return
	}

	preset, err := c.svc.UpdatePreset(id, &req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.PresetResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.PresetResponse{Code: 200, Message: "更新成功", Data: preset})
}

func (c *PresetConfigController) DeletePreset(ctx *gin.Context) {
	id, err := parsePresetIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.PresetResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	if err := c.svc.DeletePreset(id); err != nil {
		ctx.JSON(http.StatusBadRequest, model.PresetResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.PresetResponse{Code: 200, Message: "删除成功"})
}

func parsePresetIDParam(ctx *gin.Context) (uint, error) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}
