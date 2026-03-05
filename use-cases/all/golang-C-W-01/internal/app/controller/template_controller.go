package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-path-traversal-1/internal/app/model"
	"github.com/example/golang-path-traversal-1/internal/app/service"
)

type TemplateController struct {
	svc *service.TemplateService
}

func NewTemplateController(svc *service.TemplateService) *TemplateController {
	return &TemplateController{svc: svc}
}

func (c *TemplateController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/templates", c.CreateTemplate)
	r.GET("/templates", c.ListTemplates)
	r.GET("/templates/:id", c.GetTemplate)
	r.PUT("/templates/:id", c.UpdateTemplate)
	r.DELETE("/templates/:id", c.DeleteTemplate)
	r.POST("/templates/download", c.DownloadTemplate)
	r.GET("/templates/:id/download-history", c.GetDownloadHistory)
}

func (c *TemplateController) CreateTemplate(ctx *gin.Context) {
	var req model.CreateTemplateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.TemplateResponse{Code: 400, Message: err.Error()})
		return
	}

	t, err := c.svc.CreateTemplate(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.TemplateResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.TemplateResponse{Code: 200, Message: "创建成功", Data: t})
}

func (c *TemplateController) ListTemplates(ctx *gin.Context) {
	tenantID := ctx.Query("tenant_id")
	if tenantID == "" {
		ctx.JSON(http.StatusBadRequest, model.TemplateResponse{Code: 400, Message: "tenant_id 不能为空"})
		return
	}

	limitStr := ctx.DefaultQuery("limit", "20")
	offsetStr := ctx.DefaultQuery("offset", "0")
	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	ts, err := c.svc.ListTemplates(tenantID, limit, offset)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.TemplateResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.TemplateResponse{Code: 200, Message: "ok", Data: ts})
}

func (c *TemplateController) GetTemplate(ctx *gin.Context) {
	id, err := parseTemplateIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.TemplateResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	t, err := c.svc.GetTemplate(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, model.TemplateResponse{Code: 404, Message: "模板不存在"})
		return
	}
	ctx.JSON(http.StatusOK, model.TemplateResponse{Code: 200, Message: "ok", Data: t})
}

func (c *TemplateController) UpdateTemplate(ctx *gin.Context) {
	id, err := parseTemplateIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.TemplateResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	var req model.UpdateTemplateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.TemplateResponse{Code: 400, Message: err.Error()})
		return
	}

	t, err := c.svc.UpdateTemplate(id, &req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.TemplateResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.TemplateResponse{Code: 200, Message: "更新成功", Data: t})
}

func (c *TemplateController) DeleteTemplate(ctx *gin.Context) {
	id, err := parseTemplateIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.TemplateResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	if err := c.svc.DeleteTemplate(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, model.TemplateResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.TemplateResponse{Code: 200, Message: "删除成功"})
}

func (c *TemplateController) DownloadTemplate(ctx *gin.Context) {
	var req model.DownloadRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.TemplateResponse{Code: 400, Message: err.Error()})
		return
	}

	filePath, contentType, err := c.svc.DownloadTemplate(&req, ctx.ClientIP())
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.TemplateResponse{Code: 400, Message: err.Error()})
		return
	}

	ctx.Header("Content-Type", contentType)
	ctx.File(filePath)
}

func (c *TemplateController) GetDownloadHistory(ctx *gin.Context) {
	id, err := parseTemplateIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.TemplateResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	limitStr := ctx.DefaultQuery("limit", "20")
	offsetStr := ctx.DefaultQuery("offset", "0")
	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	history, err := c.svc.GetDownloadHistory(id, limit, offset)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.TemplateResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.TemplateResponse{Code: 200, Message: "ok", Data: history})
}

func parseTemplateIDParam(ctx *gin.Context) (uint, error) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}
