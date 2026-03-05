package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-path-traversal-1/internal/app/model"
	"github.com/example/golang-path-traversal-1/internal/app/service"
)

type PublishController struct {
	publishSvc  *service.PublishService
	dispatchSvc *service.ContentDispatchService
}

func NewPublishController(publishSvc *service.PublishService, dispatchSvc *service.ContentDispatchService) *PublishController {
	return &PublishController{publishSvc: publishSvc, dispatchSvc: dispatchSvc}
}

func (c *PublishController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/cms/templates/:id/publish", c.PublishTemplate)
	r.GET("/cms/templates/:id/publish-history", c.GetPublishHistory)
	r.POST("/cms/content/action", c.ContentAction)
}

func (c *PublishController) PublishTemplate(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.TemplateResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	var body struct {
		PublishedBy string `json:"published_by"`
		Version     string `json:"version"`
	}
	ctx.ShouldBindJSON(&body)

	record, err := c.publishSvc.PublishTemplate(uint(id), body.PublishedBy, body.Version)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.TemplateResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.TemplateResponse{Code: 200, Message: "发布成功", Data: record})
}

func (c *PublishController) GetPublishHistory(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.TemplateResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	limitStr := ctx.DefaultQuery("limit", "20")
	offsetStr := ctx.DefaultQuery("offset", "0")
	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)

	history, err := c.publishSvc.GetPublishHistory(uint(id), limit, offset)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.TemplateResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.TemplateResponse{Code: 200, Message: "ok", Data: history})
}

func (c *PublishController) ContentAction(ctx *gin.Context) {
	var req model.ContentActionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.TemplateResponse{Code: 400, Message: err.Error()})
		return
	}

	filePath, contentType, err := c.dispatchSvc.Execute(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.TemplateResponse{Code: 400, Message: err.Error()})
		return
	}

	if filePath != "" {
		ctx.Header("Content-Type", contentType)
		ctx.File(filePath)
		return
	}
	ctx.JSON(http.StatusOK, model.TemplateResponse{Code: 200, Message: "操作完成"})
}
