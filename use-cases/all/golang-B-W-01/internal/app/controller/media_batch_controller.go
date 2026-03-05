package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-rce-1/internal/app/model"
	"github.com/example/golang-rce-1/internal/app/service"
)

type MediaBatchController struct {
	dispatchSvc *service.MediaDispatchService
	batchSvc    *service.BatchService
}

func NewMediaBatchController(dispatchSvc *service.MediaDispatchService, batchSvc *service.BatchService) *MediaBatchController {
	return &MediaBatchController{dispatchSvc: dispatchSvc, batchSvc: batchSvc}
}

func (c *MediaBatchController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/media/dispatch", c.DispatchTask)
	r.GET("/media/jobs", c.ListJobs)
	r.GET("/media/jobs/:id", c.GetJob)
	r.GET("/media/stats", c.GetBatchStats)
}

func (c *MediaBatchController) DispatchTask(ctx *gin.Context) {
	var req model.DispatchRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.TranscodeResponse{Code: 400, Message: err.Error()})
		return
	}

	if err := c.dispatchSvc.Dispatch(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.TranscodeResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.TranscodeResponse{Code: 200, Message: "任务已分发"})
}

func (c *MediaBatchController) ListJobs(ctx *gin.Context) {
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

	jobs, err := c.dispatchSvc.ListJobs(tenantID, limit, offset)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.TranscodeResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.TranscodeResponse{Code: 200, Message: "ok", Data: jobs})
}

func (c *MediaBatchController) GetJob(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.TranscodeResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	job, err := c.dispatchSvc.GetJobStatus(uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, model.TranscodeResponse{Code: 404, Message: "任务不存在"})
		return
	}
	ctx.JSON(http.StatusOK, model.TranscodeResponse{Code: 200, Message: "ok", Data: job})
}

func (c *MediaBatchController) GetBatchStats(ctx *gin.Context) {
	tenantID := ctx.Query("tenant_id")
	if tenantID == "" {
		ctx.JSON(http.StatusBadRequest, model.TranscodeResponse{Code: 400, Message: "tenant_id 不能为空"})
		return
	}

	stats, err := c.batchSvc.GetBatchStats(tenantID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.TranscodeResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.TranscodeResponse{Code: 200, Message: "ok", Data: stats})
}
