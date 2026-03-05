package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-path-traversal-3/internal/app/model"
	"github.com/example/golang-path-traversal-3/internal/app/service"
	"github.com/example/golang-path-traversal-3/internal/app/util"
)

type AuditScheduleController struct {
	scheduleSvc *service.AuditScheduleService
}

func NewAuditScheduleController(scheduleSvc *service.AuditScheduleService) *AuditScheduleController {
	return &AuditScheduleController{scheduleSvc: scheduleSvc}
}

func (c *AuditScheduleController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/audit/schedules", c.CreateSchedule)
	r.GET("/audit/schedules", c.ListSchedules)
	r.DELETE("/audit/schedules/:id", c.DeleteSchedule)
	r.POST("/audit/schedules/run-due", c.RunDueSchedules)
}

func (c *AuditScheduleController) CreateSchedule(ctx *gin.Context) {
	var req model.CreateScheduleRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: err.Error()})
		return
	}

	if err := util.ValidateScheduleLogDir(req.LogDir); err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: "日志目录不合法: " + err.Error()})
		return
	}

	schedule, err := c.scheduleSvc.CreateSchedule(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.LogExportResponse{Code: 200, Message: "调度任务创建成功", Data: schedule})
}

func (c *AuditScheduleController) ListSchedules(ctx *gin.Context) {
	tenantID := ctx.Query("tenant_id")
	if tenantID == "" {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: "tenant_id 不能为空"})
		return
	}

	schedules, err := c.scheduleSvc.ListSchedules(tenantID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.LogExportResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.LogExportResponse{Code: 200, Message: "ok", Data: schedules})
}

func (c *AuditScheduleController) DeleteSchedule(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	if err := c.scheduleSvc.DeleteSchedule(uint(id)); err != nil {
		ctx.JSON(http.StatusInternalServerError, model.LogExportResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.LogExportResponse{Code: 200, Message: "删除成功"})
}

func (c *AuditScheduleController) RunDueSchedules(ctx *gin.Context) {
	count, err := c.scheduleSvc.RunDueSchedules()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.LogExportResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.LogExportResponse{
		Code:    200,
		Message: "执行完成",
		Data:    map[string]int{"executed": count},
	})
}
