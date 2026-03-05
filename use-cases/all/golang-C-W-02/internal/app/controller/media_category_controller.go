package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-path-traversal-2/internal/app/model"
	"github.com/example/golang-path-traversal-2/internal/app/service"
)

type MediaCategoryController struct {
	svc *service.MediaCategoryService
}

func NewMediaCategoryController(svc *service.MediaCategoryService) *MediaCategoryController {
	return &MediaCategoryController{svc: svc}
}

func (c *MediaCategoryController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/media/categories", c.CreateCategory)
	r.GET("/media/categories", c.ListCategories)
	r.GET("/media/categories/type/:mediaType", c.GetByMediaType)
}

func (c *MediaCategoryController) CreateCategory(ctx *gin.Context) {
	var body struct {
		TenantID    string `json:"tenant_id" binding:"required"`
		Name        string `json:"name" binding:"required"`
		MediaType   string `json:"media_type" binding:"required"`
		Description string `json:"description"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, model.UploadResponse{Code: 400, Message: err.Error()})
		return
	}

	cat, err := c.svc.CreateCategory(body.TenantID, body.Name, body.MediaType, body.Description)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.UploadResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.UploadResponse{Code: 200, Message: "媒体分类创建成功", Data: cat})
}

func (c *MediaCategoryController) ListCategories(ctx *gin.Context) {
	tenantID := ctx.Query("tenant_id")
	if tenantID == "" {
		ctx.JSON(http.StatusBadRequest, model.UploadResponse{Code: 400, Message: "tenant_id 不能为空"})
		return
	}
	cats, err := c.svc.ListCategories(tenantID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.UploadResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.UploadResponse{Code: 200, Message: "ok", Data: cats})
}

func (c *MediaCategoryController) GetByMediaType(ctx *gin.Context) {
	mediaType := ctx.Param("mediaType")
	tenantID := ctx.Query("tenant_id")

	cats, err := c.svc.GetCategoriesByType(tenantID, mediaType)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.UploadResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.UploadResponse{Code: 200, Message: "ok", Data: cats})
}
