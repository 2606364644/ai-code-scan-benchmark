package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-path-traversal-2/internal/app/model"
	"github.com/example/golang-path-traversal-2/internal/app/service"
)

type ImageProcessController struct {
	svc            *service.ImageProcessService
	pipelineSvc    *service.UploadPipelineService
}

func NewImageProcessController(svc *service.ImageProcessService, pipelineSvc *service.UploadPipelineService) *ImageProcessController {
	return &ImageProcessController{svc: svc, pipelineSvc: pipelineSvc}
}

func (c *ImageProcessController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/media/files/:id/thumbnail", c.GenerateThumbnail)
	r.GET("/media/files/:id/processed", c.GetProcessedImages)
	r.POST("/media/upload", c.Upload)
}

func (c *ImageProcessController) GenerateThumbnail(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.UploadResponse{Code: 400, Message: "无效的文件 ID"})
		return
	}

	preset := ctx.DefaultQuery("preset", "thumbnail_md")

	task, err := c.svc.GenerateThumbnail(uint(id), preset)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.UploadResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.UploadResponse{Code: 200, Message: "缩略图生成成功", Data: task})
}

func (c *ImageProcessController) GetProcessedImages(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.UploadResponse{Code: 400, Message: "无效的文件 ID"})
		return
	}

	tasks, err := c.svc.GetProcessedImages(uint(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.UploadResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.UploadResponse{Code: 200, Message: "ok", Data: tasks})
}

func (c *ImageProcessController) Upload(ctx *gin.Context) {
	tenantID := ctx.Query("tenant_id")
	userID := ctx.Query("user_id")
	if tenantID == "" {
		ctx.JSON(http.StatusBadRequest, model.UploadResponse{Code: 400, Message: "tenant_id 不能为空"})
		return
	}

	header, src, err := ctx.Request.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.UploadResponse{Code: 400, Message: "获取上传文件失败"})
		return
	}
	defer src.Close()

	file, err := c.pipelineSvc.HandleUpload(tenantID, userID, header, src)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.UploadResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.UploadResponse{Code: 200, Message: "上传成功", Data: file})
}
