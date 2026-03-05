package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-rce-2/internal/app/model"
	"github.com/example/golang-rce-2/internal/app/service"
)

type ReportController struct {
	reportSvc   *service.ReportService
	pipelineSvc *service.PipelineService
}

func NewReportController(reportSvc *service.ReportService, pipelineSvc *service.PipelineService) *ReportController {
	return &ReportController{reportSvc: reportSvc, pipelineSvc: pipelineSvc}
}

func (c *ReportController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/quality/reports", c.GenerateReport)
	r.GET("/quality/reports", c.ListReports)
	r.GET("/quality/reports/:id", c.GetReport)
	r.POST("/quality/pipelines/:id/run", c.RunPipeline)
	r.GET("/quality/pipelines/steps", c.GetPipelineSteps)
}

func (c *ReportController) GenerateReport(ctx *gin.Context) {
	var req model.CreateReportRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.AnalysisResponse{Code: 400, Message: err.Error()})
		return
	}

	report, err := c.reportSvc.GenerateReport(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.AnalysisResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.AnalysisResponse{Code: 200, Message: "报告生成成功", Data: report})
}

func (c *ReportController) ListReports(ctx *gin.Context) {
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

	reports, err := c.reportSvc.ListReports(tenantID, limit, offset)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.AnalysisResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.AnalysisResponse{Code: 200, Message: "ok", Data: reports})
}

func (c *ReportController) GetReport(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.AnalysisResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	report, err := c.reportSvc.GetReport(uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, model.AnalysisResponse{Code: 404, Message: "报告不存在"})
		return
	}
	ctx.JSON(http.StatusOK, model.AnalysisResponse{Code: 200, Message: "ok", Data: report})
}

func (c *ReportController) RunPipeline(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.AnalysisResponse{Code: 400, Message: "无效的任务 ID"})
		return
	}

	var body struct {
		Steps []string `json:"steps"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, model.AnalysisResponse{Code: 400, Message: err.Error()})
		return
	}

	if err := c.pipelineSvc.ExecutePipeline(uint(id), body.Steps); err != nil {
		ctx.JSON(http.StatusBadRequest, model.AnalysisResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.AnalysisResponse{Code: 200, Message: "流水线执行完成"})
}

func (c *ReportController) GetPipelineSteps(ctx *gin.Context) {
	steps := c.pipelineSvc.GetPipelineSteps()
	ctx.JSON(http.StatusOK, model.AnalysisResponse{Code: 200, Message: "ok", Data: steps})
}
