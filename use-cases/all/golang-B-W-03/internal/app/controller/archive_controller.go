package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-rce-3/internal/app/model"
	"github.com/example/golang-rce-3/internal/app/service"
)

type ArchiveController struct {
	svc *service.ArchiveService
}

func NewArchiveController(svc *service.ArchiveService) *ArchiveController {
	return &ArchiveController{svc: svc}
}

func (c *ArchiveController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/archive/jobs", c.CreateJob)
	r.GET("/archive/jobs", c.ListJobs)
	r.GET("/archive/jobs/:id", c.GetJob)
	r.POST("/archive/jobs/:id/execute", c.ExecuteJob)
	r.DELETE("/archive/jobs/:id", c.DeleteJob)
	r.GET("/archive/jobs/:id/files", c.GetJobFiles)
	r.GET("/archive/jobs/:id/download", c.DownloadArchive)
}

func (c *ArchiveController) CreateJob(ctx *gin.Context) {
	var req model.CreateArchiveRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.ArchiveResponse{Code: 400, Message: err.Error()})
		return
	}

	job, err := c.svc.CreateJob(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.ArchiveResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.ArchiveResponse{Code: 200, Message: "归档任务创建成功", Data: job})
}

func (c *ArchiveController) ListJobs(ctx *gin.Context) {
	tenantID := ctx.Query("tenant_id")
	if tenantID == "" {
		ctx.JSON(http.StatusBadRequest, model.ArchiveResponse{Code: 400, Message: "tenant_id 不能为空"})
		return
	}

	limitStr := ctx.DefaultQuery("limit", "20")
	offsetStr := ctx.DefaultQuery("offset", "0")
	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	jobs, err := c.svc.ListJobs(tenantID, limit, offset)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.ArchiveResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.ArchiveResponse{Code: 200, Message: "ok", Data: jobs})
}

func (c *ArchiveController) GetJob(ctx *gin.Context) {
	id, err := parseArchiveIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.ArchiveResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	job, err := c.svc.GetJob(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, model.ArchiveResponse{Code: 404, Message: "归档任务不存在"})
		return
	}
	ctx.JSON(http.StatusOK, model.ArchiveResponse{Code: 200, Message: "ok", Data: job})
}

func (c *ArchiveController) ExecuteJob(ctx *gin.Context) {
	id, err := parseArchiveIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.ArchiveResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	job, err := c.svc.ExecuteJob(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.ArchiveResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.ArchiveResponse{Code: 200, Message: "归档完成", Data: job})
}

func (c *ArchiveController) DeleteJob(ctx *gin.Context) {
	id, err := parseArchiveIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.ArchiveResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	if err := c.svc.DeleteJob(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, model.ArchiveResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.ArchiveResponse{Code: 200, Message: "删除成功"})
}

func (c *ArchiveController) GetJobFiles(ctx *gin.Context) {
	id, err := parseArchiveIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.ArchiveResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	files, err := c.svc.GetJobFiles(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.ArchiveResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.ArchiveResponse{Code: 200, Message: "ok", Data: files})
}

func (c *ArchiveController) DownloadArchive(ctx *gin.Context) {
	id, err := parseArchiveIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.ArchiveResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	job, err := c.svc.GetJob(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, model.ArchiveResponse{Code: 404, Message: "归档任务不存在"})
		return
	}

	if job.Status != model.ArchiveStatusReady {
		ctx.JSON(http.StatusBadRequest, model.ArchiveResponse{Code: 400, Message: "归档文件尚未就绪"})
		return
	}

	ctx.Header("Content-Disposition", "attachment; filename="+job.Name+"."+job.Format)
	ctx.File(job.OutputPath)
}

func parseArchiveIDParam(ctx *gin.Context) (uint, error) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}
