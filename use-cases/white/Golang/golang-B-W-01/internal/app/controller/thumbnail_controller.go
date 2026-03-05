package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-rce-1/internal/app/model"
	"github.com/example/golang-rce-1/internal/app/service"
)

type ThumbnailController struct {
	svc *service.ThumbnailService
}

func NewThumbnailController(svc *service.ThumbnailService) *ThumbnailController {
	return &ThumbnailController{svc: svc}
}

func (c *ThumbnailController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/thumbnail/tasks", c.CreateTask)
	r.GET("/thumbnail/tasks", c.ListTasks)
	r.GET("/thumbnail/tasks/:id", c.GetTask)
	r.POST("/thumbnail/tasks/:id/generate", c.Generate)
}

func (c *ThumbnailController) CreateTask(ctx *gin.Context) {
	var req model.CreateThumbnailRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.TranscodeResponse{Code: 400, Message: err.Error()})
		return
	}

	task, err := c.svc.CreateTask(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.TranscodeResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.TranscodeResponse{Code: 200, Message: "缩略图任务创建成功", Data: task})
}

func (c *ThumbnailController) ListTasks(ctx *gin.Context) {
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

func (c *ThumbnailController) GetTask(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.TranscodeResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	task, err := c.svc.GetTask(uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, model.TranscodeResponse{Code: 404, Message: "任务不存在"})
		return
	}
	ctx.JSON(http.StatusOK, model.TranscodeResponse{Code: 200, Message: "ok", Data: task})
}

func (c *ThumbnailController) Generate(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.TranscodeResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	if err := c.svc.Generate(uint(id)); err != nil {
		ctx.JSON(http.StatusBadRequest, model.TranscodeResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.TranscodeResponse{Code: 200, Message: "缩略图生成完成"})
}
