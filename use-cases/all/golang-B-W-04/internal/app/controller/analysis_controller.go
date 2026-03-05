package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-rce-4/internal/app/model"
	"github.com/example/golang-rce-4/internal/app/service"
)

type AnalysisController struct {
	svc *service.AnalysisService
}

func NewAnalysisController(svc *service.AnalysisService) *AnalysisController {
	return &AnalysisController{svc: svc}
}

func (c *AnalysisController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/analysis/tasks", c.CreateTask)
	r.GET("/analysis/tasks", c.ListTasks)
	r.GET("/analysis/tasks/:id", c.GetTask)
	r.POST("/analysis/tasks/:id/execute", c.ExecuteTask)
	r.DELETE("/analysis/tasks/:id", c.DeleteTask)
	r.GET("/analysis/tasks/:id/issues", c.GetIssues)
}

func (c *AnalysisController) CreateTask(ctx *gin.Context) {
	var req model.CreateAnalysisRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.AnalysisResponse{Code: 400, Message: err.Error()})
		return
	}

	task, err := c.svc.CreateTask(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.AnalysisResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.AnalysisResponse{Code: 200, Message: "分析任务创建成功", Data: task})
}

func (c *AnalysisController) ListTasks(ctx *gin.Context) {
	tenantID := ctx.Query("tenant_id")
	if tenantID == "" {
		ctx.JSON(http.StatusBadRequest, model.AnalysisResponse{Code: 400, Message: "tenant_id 不能为空"})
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
		ctx.JSON(http.StatusInternalServerError, model.AnalysisResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.AnalysisResponse{Code: 200, Message: "ok", Data: tasks})
}

func (c *AnalysisController) GetTask(ctx *gin.Context) {
	id, err := parseAnalysisIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.AnalysisResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	task, err := c.svc.GetTask(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, model.AnalysisResponse{Code: 404, Message: "任务不存在"})
		return
	}
	ctx.JSON(http.StatusOK, model.AnalysisResponse{Code: 200, Message: "ok", Data: task})
}

func (c *AnalysisController) ExecuteTask(ctx *gin.Context) {
	id, err := parseAnalysisIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.AnalysisResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	task, err := c.svc.ExecuteTask(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.AnalysisResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.AnalysisResponse{Code: 200, Message: "分析完成", Data: task})
}

func (c *AnalysisController) DeleteTask(ctx *gin.Context) {
	id, err := parseAnalysisIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.AnalysisResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	if err := c.svc.DeleteTask(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, model.AnalysisResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.AnalysisResponse{Code: 200, Message: "删除成功"})
}

func (c *AnalysisController) GetIssues(ctx *gin.Context) {
	id, err := parseAnalysisIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.AnalysisResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	severity := ctx.Query("severity")
	limitStr := ctx.DefaultQuery("limit", "50")
	offsetStr := ctx.DefaultQuery("offset", "0")
	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)
	if limit <= 0 || limit > 500 {
		limit = 50
	}

	issues, err := c.svc.GetIssues(id, severity, limit, offset)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.AnalysisResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.AnalysisResponse{Code: 200, Message: "ok", Data: issues})
}

func parseAnalysisIDParam(ctx *gin.Context) (uint, error) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}
