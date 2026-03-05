package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-path-traversal-1/internal/app/model"
	"github.com/example/golang-path-traversal-1/internal/app/service"
)

type CategoryController struct {
	svc *service.CategoryService
}

func NewCategoryController(svc *service.CategoryService) *CategoryController {
	return &CategoryController{svc: svc}
}

func (c *CategoryController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/cms/categories", c.CreateCategory)
	r.GET("/cms/categories", c.ListCategories)
	r.GET("/cms/categories/code/:code", c.GetByCode)
}

func (c *CategoryController) CreateCategory(ctx *gin.Context) {
	var body struct {
		TenantID    string `json:"tenant_id" binding:"required"`
		Name        string `json:"name" binding:"required"`
		Code        string `json:"code" binding:"required"`
		Description string `json:"description"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, model.TemplateResponse{Code: 400, Message: err.Error()})
		return
	}

	cat, err := c.svc.CreateCategory(body.TenantID, body.Name, body.Code, body.Description)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.TemplateResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.TemplateResponse{Code: 200, Message: "分类创建成功", Data: cat})
}

func (c *CategoryController) ListCategories(ctx *gin.Context) {
	tenantID := ctx.Query("tenant_id")
	if tenantID == "" {
		ctx.JSON(http.StatusBadRequest, model.TemplateResponse{Code: 400, Message: "tenant_id 不能为空"})
		return
	}

	cats, err := c.svc.ListCategories(tenantID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.TemplateResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.TemplateResponse{Code: 200, Message: "ok", Data: cats})
}

func (c *CategoryController) GetByCode(ctx *gin.Context) {
	code := ctx.Param("code")
	cat, err := c.svc.GetCategoryByCode(code)
	if err != nil {
		ctx.JSON(http.StatusNotFound, model.TemplateResponse{Code: 404, Message: "分类不存在"})
		return
	}
	ctx.JSON(http.StatusOK, model.TemplateResponse{Code: 200, Message: "ok", Data: cat})
}
