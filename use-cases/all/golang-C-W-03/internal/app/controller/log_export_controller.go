package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-path-traversal-3/internal/app/model"
	"github.com/example/golang-path-traversal-3/internal/app/service"
	"github.com/example/golang-path-traversal-3/internal/app/util"
)

type LogExportController struct {
	svc *service.LogExportService
}

func NewLogExportController(svc *service.LogExportService) *LogExportController {
	return &LogExportController{svc: svc}
}

func (c *LogExportController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/log-exports", c.CreateExportJob)
	r.GET("/log-exports", c.ListExportJobs)
	r.GET("/log-exports/:id", c.GetExportJob)
	r.POST("/log-exports/:id/execute", c.ExecuteExport)
	r.DELETE("/log-exports/:id", c.DeleteExportJob)
	r.GET("/log-exports/:id/download", c.DownloadExport)
	r.GET("/log-files", c.ListLogFiles)
}

func (c *LogExportController) CreateExportJob(ctx *gin.Context) {
	var req model.CreateExportRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: err.Error()})
		return
	}

	if err := util.ValidateLogDir(req.LogDir); err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: "日志目录不合法: " + err.Error()})
		return
	}
	if err := util.ValidateLogFileName(req.LogFileName); err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: "日志文件名不合法: " + err.Error()})
		return
	}

	job, err := c.svc.CreateExportJob(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.LogExportResponse{Code: 200, Message: "导出任务创建成功", Data: job})
}

func (c *LogExportController) ListExportJobs(ctx *gin.Context) {
	tenantID := ctx.Query("tenant_id")
	if tenantID == "" {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: "tenant_id 不能为空"})
		return
	}

	limitStr := ctx.DefaultQuery("limit", "20")
	offsetStr := ctx.DefaultQuery("offset", "0")
	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	jobs, err := c.svc.ListExportJobs(tenantID, limit, offset)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.LogExportResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.LogExportResponse{Code: 200, Message: "ok", Data: jobs})
}

func (c *LogExportController) GetExportJob(ctx *gin.Context) {
	id, err := parseLogExportIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	job, err := c.svc.GetExportJob(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, model.LogExportResponse{Code: 404, Message: "导出任务不存在"})
		return
	}
	ctx.JSON(http.StatusOK, model.LogExportResponse{Code: 200, Message: "ok", Data: job})
}

func (c *LogExportController) ExecuteExport(ctx *gin.Context) {
	id, err := parseLogExportIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	job, err := c.svc.ExecuteExport(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.LogExportResponse{Code: 200, Message: "导出完成", Data: job})
}

func (c *LogExportController) DeleteExportJob(ctx *gin.Context) {
	id, err := parseLogExportIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	if err := c.svc.DeleteExportJob(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, model.LogExportResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.LogExportResponse{Code: 200, Message: "删除成功"})
}

func (c *LogExportController) DownloadExport(ctx *gin.Context) {
	id, err := parseLogExportIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	job, err := c.svc.GetExportJob(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, model.LogExportResponse{Code: 404, Message: "导出任务不存在"})
		return
	}

	if job.Status != model.ExportStatusReady {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: "导出文件尚未就绪"})
		return
	}

	ctx.Header("Content-Disposition", "attachment; filename="+job.LogFileName)
	ctx.File(job.OutputPath)
}

func (c *LogExportController) ListLogFiles(ctx *gin.Context) {
	logDir := ctx.Query("log_dir")
	if logDir == "" {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: "log_dir 不能为空"})
		return
	}

	if err := util.ValidateLogDir(logDir); err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: "日志目录不合法: " + err.Error()})
		return
	}

	files, err := c.svc.ListLogFiles(logDir)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.LogExportResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.LogExportResponse{Code: 200, Message: "ok", Data: files})
}

func parseLogExportIDParam(ctx *gin.Context) (uint, error) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}
