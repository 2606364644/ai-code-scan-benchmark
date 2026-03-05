package controller

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-path-traversal-2/internal/app/model"
	"github.com/example/golang-path-traversal-2/internal/app/service"
	"github.com/example/golang-path-traversal-2/internal/app/util"
)

type UserFileController struct {
	svc *service.UserFileService
}

func NewUserFileController(svc *service.UserFileService) *UserFileController {
	return &UserFileController{svc: svc}
}

func (c *UserFileController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/files/upload", c.UploadFile)
	r.GET("/files", c.ListFiles)
	r.GET("/files/:id", c.GetFile)
	r.GET("/files/:id/preview", c.PreviewFile)
	r.DELETE("/files/:id", c.DeleteFile)
	r.GET("/files/storage/usage", c.GetStorageUsage)
}

func (c *UserFileController) UploadFile(ctx *gin.Context) {
	tenantID := ctx.PostForm("tenant_id")
	userID := ctx.PostForm("user_id")

	if strings.TrimSpace(tenantID) == "" {
		ctx.JSON(http.StatusBadRequest, model.UploadResponse{Code: 400, Message: "tenant_id 不能为空"})
		return
	}

	fileHeader, err := ctx.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.UploadResponse{Code: 400, Message: "未找到上传文件"})
		return
	}

	_, err = util.ValidateUploadFileName(fileHeader.Filename)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.UploadResponse{Code: 400, Message: err.Error()})
		return
	}

	if fileHeader.Size > model.MaxUploadSize {
		ctx.JSON(http.StatusBadRequest, model.UploadResponse{Code: 400, Message: "文件大小超过限制"})
		return
	}

	src, err := fileHeader.Open()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.UploadResponse{Code: 500, Message: "打开上传文件失败"})
		return
	}
	defer src.Close()

	userFile, err := c.svc.UploadFile(tenantID, userID, fileHeader, src)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.UploadResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.UploadResponse{Code: 200, Message: "上传成功", Data: userFile})
}

func (c *UserFileController) ListFiles(ctx *gin.Context) {
	tenantID := ctx.Query("tenant_id")
	userID := ctx.Query("user_id")
	if tenantID == "" {
		ctx.JSON(http.StatusBadRequest, model.UploadResponse{Code: 400, Message: "tenant_id 不能为空"})
		return
	}

	limitStr := ctx.DefaultQuery("limit", "20")
	offsetStr := ctx.DefaultQuery("offset", "0")
	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	files, err := c.svc.ListFiles(tenantID, userID, limit, offset)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.UploadResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.UploadResponse{Code: 200, Message: "ok", Data: files})
}

func (c *UserFileController) GetFile(ctx *gin.Context) {
	id, err := parseFileIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.UploadResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	f, err := c.svc.GetFile(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, model.UploadResponse{Code: 404, Message: "文件不存在"})
		return
	}
	ctx.JSON(http.StatusOK, model.UploadResponse{Code: 200, Message: "ok", Data: f})
}

func (c *UserFileController) PreviewFile(ctx *gin.Context) {
	id, err := parseFileIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.UploadResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	tenantID := ctx.Query("tenant_id")
	userID := ctx.Query("user_id")

	if strings.TrimSpace(tenantID) == "" {
		ctx.JSON(http.StatusBadRequest, model.UploadResponse{Code: 400, Message: "tenant_id 不能为空"})
		return
	}

	req := &model.PreviewRequest{
		FileID:   id,
		TenantID: tenantID,
		UserID:   userID,
	}

	filePath, contentType, err := c.svc.PreviewFile(req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.UploadResponse{Code: 400, Message: err.Error()})
		return
	}

	ctx.Header("Content-Type", contentType)
	ctx.File(filePath)
}

func (c *UserFileController) DeleteFile(ctx *gin.Context) {
	id, err := parseFileIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.UploadResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	if err := c.svc.DeleteFile(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, model.UploadResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.UploadResponse{Code: 200, Message: "删除成功"})
}

func (c *UserFileController) GetStorageUsage(ctx *gin.Context) {
	tenantID := ctx.Query("tenant_id")
	if tenantID == "" {
		ctx.JSON(http.StatusBadRequest, model.UploadResponse{Code: 400, Message: "tenant_id 不能为空"})
		return
	}

	total, err := c.svc.GetStorageUsage(tenantID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.UploadResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.UploadResponse{Code: 200, Message: "ok", Data: map[string]interface{}{
		"tenant_id":   tenantID,
		"total_bytes": total,
	}})
}

func parseFileIDParam(ctx *gin.Context) (uint, error) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}
