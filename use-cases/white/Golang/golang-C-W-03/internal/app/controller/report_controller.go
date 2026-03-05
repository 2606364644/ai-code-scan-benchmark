package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-path-traversal-3/internal/app/model"
	"github.com/example/golang-path-traversal-3/internal/app/service"
)

type AuditReportController struct {
	reportSvc    *service.AuditReportService
	processorSvc *service.AuditProcessorService
}

func NewAuditReportController(
	reportSvc *service.AuditReportService,
	processorSvc *service.AuditProcessorService,
) *AuditReportController {
	return &AuditReportController{
		reportSvc:    reportSvc,
		processorSvc: processorSvc,
	}
}

func (c *AuditReportController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/audit/reports", c.CreateReport)
	r.GET("/audit/reports", c.ListReports)
	r.GET("/audit/reports/:id", c.GetReport)
	r.POST("/audit/reports/:id/generate", c.GenerateReport)
	r.DELETE("/audit/reports/:id", c.DeleteReport)
	r.POST("/audit/operations", c.RunOperation)
}

func (c *AuditReportController) CreateReport(ctx *gin.Context) {
	var req model.CreateReportRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: err.Error()})
		return
	}

	report, err := c.reportSvc.CreateReport(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.LogExportResponse{Code: 200, Message: "报告创建成功", Data: report})
}

func (c *AuditReportController) ListReports(ctx *gin.Context) {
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

	reports, err := c.reportSvc.ListReports(tenantID, limit, offset)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.LogExportResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.LogExportResponse{Code: 200, Message: "ok", Data: reports})
}

func (c *AuditReportController) GetReport(ctx *gin.Context) {
	id, err := parseAuditIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	report, err := c.reportSvc.GetReport(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, model.LogExportResponse{Code: 404, Message: "报告不存在"})
		return
	}
	ctx.JSON(http.StatusOK, model.LogExportResponse{Code: 200, Message: "ok", Data: report})
}

func (c *AuditReportController) GenerateReport(ctx *gin.Context) {
	id, err := parseAuditIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	report, err := c.reportSvc.GenerateReport(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.LogExportResponse{Code: 200, Message: "报告生成成功", Data: report})
}

func (c *AuditReportController) DeleteReport(ctx *gin.Context) {
	id, err := parseAuditIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	if err := c.reportSvc.DeleteReport(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, model.LogExportResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.LogExportResponse{Code: 200, Message: "删除成功"})
}

func (c *AuditReportController) RunOperation(ctx *gin.Context) {
	var req model.AuditOperationRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: err.Error()})
		return
	}

	result, err := c.processorSvc.RunOperation(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.LogExportResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.LogExportResponse{Code: 200, Message: "操作执行成功", Data: result})
}

func parseAuditIDParam(ctx *gin.Context) (uint, error) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}
