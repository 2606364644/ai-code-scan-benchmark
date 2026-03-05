package controller

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-rce-3/internal/app/model"
	"github.com/example/golang-rce-3/internal/app/repository"
	"github.com/example/golang-rce-3/internal/app/service"
	"github.com/example/golang-rce-3/internal/app/util"
)

type DocumentController struct {
	docRepo *repository.DocumentRepository
	tagSvc  *service.TagService
}

func NewDocumentController(docRepo *repository.DocumentRepository, tagSvc *service.TagService) *DocumentController {
	return &DocumentController{
		docRepo: docRepo,
		tagSvc:  tagSvc,
	}
}

func (c *DocumentController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/docs", c.CreateDocument)
	r.GET("/docs", c.ListDocuments)
	r.GET("/docs/:id", c.GetDocument)
	r.DELETE("/docs/:id", c.DeleteDocument)
	r.POST("/docs/:id/tags", c.AddTag)
	r.GET("/docs/:id/tags", c.GetTags)
}

func (c *DocumentController) CreateDocument(ctx *gin.Context) {
	var doc model.Document
	if err := ctx.ShouldBindJSON(&doc); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if err := util.ValidateDocumentTitle(doc.Title); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if _, err := util.SanitizeFileName(doc.FileName); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	doc.TenantID = util.SanitizeTenantID(doc.TenantID)
	if doc.TenantID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "tenant_id 不能为空"})
		return
	}

	doc.Category = strings.TrimSpace(doc.Category)
	doc.Status = model.DocumentStatusActive

	if err := c.docRepo.Create(&doc); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "创建文档失败"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"code": 200, "message": "创建成功", "data": doc})
}

func (c *DocumentController) ListDocuments(ctx *gin.Context) {
	tenantID := ctx.Query("tenant_id")
	if tenantID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "tenant_id 不能为空"})
		return
	}

	category := ctx.Query("category")

	if category != "" {
		docs, err := c.docRepo.FindByCategory(tenantID, category)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
			return
		}
		ctx.JSON(http.StatusOK, gin.H{"code": 200, "message": "ok", "data": docs})
		return
	}

	limitStr := ctx.DefaultQuery("limit", "20")
	offsetStr := ctx.DefaultQuery("offset", "0")
	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	docs, err := c.docRepo.FindByTenantID(tenantID, limit, offset)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"code": 200, "message": "ok", "data": docs})
}

func (c *DocumentController) GetDocument(ctx *gin.Context) {
	id, err := parseDocIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的 ID"})
		return
	}

	doc, err := c.docRepo.FindByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "文档不存在"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"code": 200, "message": "ok", "data": doc})
}

func (c *DocumentController) DeleteDocument(ctx *gin.Context) {
	id, err := parseDocIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的 ID"})
		return
	}

	if err := c.docRepo.Delete(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"code": 200, "message": "删除成功"})
}

func (c *DocumentController) AddTag(ctx *gin.Context) {
	id, err := parseDocIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的 ID"})
		return
	}

	var req model.AddTagRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	req.DocumentID = id

	tag, err := c.tagSvc.AddTag(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"code": 200, "message": "标签添加成功", "data": tag})
}

func (c *DocumentController) GetTags(ctx *gin.Context) {
	id, err := parseDocIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的 ID"})
		return
	}

	tags, err := c.tagSvc.GetDocumentTags(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"code": 200, "message": "ok", "data": tags})
}

func parseDocIDParam(ctx *gin.Context) (uint, error) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}
