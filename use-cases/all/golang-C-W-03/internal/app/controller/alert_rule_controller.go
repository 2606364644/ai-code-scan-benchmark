package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-path-traversal-3/internal/app/model"
	"github.com/example/golang-path-traversal-3/internal/app/service"
)

type AlertRuleController struct {
	svc *service.AlertRuleService
}

func NewAlertRuleController(svc *service.AlertRuleService) *AlertRuleController {
	return &AlertRuleController{svc: svc}
}

func (c *AlertRuleController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/alerts/rules", c.CreateRule)
	r.GET("/alerts/rules", c.ListRules)
	r.GET("/alerts/rules/:id", c.GetRule)
	r.PUT("/alerts/rules/:id", c.UpdateRule)
	r.DELETE("/alerts/rules/:id", c.DeleteRule)
}

func (c *AlertRuleController) CreateRule(ctx *gin.Context) {
	var req model.CreateAlertRuleRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: err.Error()})
		return
	}

	rule, err := c.svc.CreateRule(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.LogExportResponse{Code: 200, Message: "告警规则创建成功", Data: rule})
}

func (c *AlertRuleController) ListRules(ctx *gin.Context) {
	tenantID := ctx.Query("tenant_id")
	if tenantID == "" {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: "tenant_id 不能为空"})
		return
	}

	rules, err := c.svc.ListRules(tenantID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.LogExportResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.LogExportResponse{Code: 200, Message: "ok", Data: rules})
}

func (c *AlertRuleController) GetRule(ctx *gin.Context) {
	id, err := parseAlertRuleIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	rule, err := c.svc.GetRule(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, model.LogExportResponse{Code: 404, Message: "告警规则不存在"})
		return
	}
	ctx.JSON(http.StatusOK, model.LogExportResponse{Code: 200, Message: "ok", Data: rule})
}

func (c *AlertRuleController) UpdateRule(ctx *gin.Context) {
	id, err := parseAlertRuleIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	var req model.CreateAlertRuleRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: err.Error()})
		return
	}

	rule, err := c.svc.UpdateRule(id, &req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.LogExportResponse{Code: 200, Message: "更新成功", Data: rule})
}

func (c *AlertRuleController) DeleteRule(ctx *gin.Context) {
	id, err := parseAlertRuleIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	if err := c.svc.DeleteRule(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, model.LogExportResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.LogExportResponse{Code: 200, Message: "删除成功"})
}

func parseAlertRuleIDParam(ctx *gin.Context) (uint, error) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}
