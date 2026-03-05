package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-rce-1/internal/app/model"
	"github.com/example/golang-rce-1/internal/app/service"
)

type TranscodeController struct {
	svc *service.TranscodeService
}

func NewTranscodeController(svc *service.TranscodeService) *TranscodeController {
	return &TranscodeController{svc: svc}
}

func (c *TranscodeController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/transcode/tasks", c.CreateTask)
	r.GET("/transcode/tasks", c.ListTasks)
	r.GET("/transcode/tasks/:id", c.GetTask)
	r.POST("/transcode/tasks/:id/execute", c.ExecuteTask)
	r.POST("/transcode/tasks/:id/cancel", c.CancelTask)
	r.DELETE("/transcode/tasks/:id", c.DeleteTask)
}

func (c *TranscodeController) CreateTask(ctx *gin.Context) {
	var req model.CreateTaskRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.TranscodeResponse{Code: 400, Message: err.Error()})
		return
	}

	task, err := c.svc.CreateTask(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.TranscodeResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.TranscodeResponse{Code: 200, Message: "任务创建成功", Data: task})
}

func (c *TranscodeController) ListTasks(ctx *gin.Context) {
	tenantID := ctx.Query("tenant_id")
	if tenantID == "" {
		ctx.JSON(http.StatusBadRequest, model.TranscodeResponse{Code: 400, Message: "tenant_id 不能为空"})
		return
	}

	limitStr := ctx.DefaultQuery("limit", "20")
	offsetStr := ctx.DefaultQuery("offset", "0")
	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	tasks, err := c.svc.ListTasks(tenantID, limit, offset)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.TranscodeResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.TranscodeResponse{Code: 200, Message: "ok", Data: tasks})
}

func (c *TranscodeController) GetTask(ctx *gin.Context) {
	id, err := parseTranscodeIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.TranscodeResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	task, err := c.svc.GetTask(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, model.TranscodeResponse{Code: 404, Message: "任务不存在"})
		return
	}
	ctx.JSON(http.StatusOK, model.TranscodeResponse{Code: 200, Message: "ok", Data: task})
}

func (c *TranscodeController) ExecuteTask(ctx *gin.Context) {
	id, err := parseTranscodeIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.TranscodeResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	task, err := c.svc.ExecuteTask(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.TranscodeResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.TranscodeResponse{Code: 200, Message: "任务执行完成", Data: task})
}

func (c *TranscodeController) CancelTask(ctx *gin.Context) {
	id, err := parseTranscodeIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.TranscodeResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	if err := c.svc.CancelTask(id); err != nil {
		ctx.JSON(http.StatusBadRequest, model.TranscodeResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.TranscodeResponse{Code: 200, Message: "任务已取消"})
}

func (c *TranscodeController) DeleteTask(ctx *gin.Context) {
	id, err := parseTranscodeIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.TranscodeResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	if err := c.svc.DeleteTask(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, model.TranscodeResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.TranscodeResponse{Code: 200, Message: "删除成功"})
}

func parseTranscodeIDParam(ctx *gin.Context) (uint, error) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}
