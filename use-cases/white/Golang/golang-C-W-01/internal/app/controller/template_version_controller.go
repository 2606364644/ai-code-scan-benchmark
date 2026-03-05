package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-path-traversal-1/internal/app/model"
	"github.com/example/golang-path-traversal-1/internal/app/service"
)

type TemplateVersionController struct {
	svc *service.TemplateVersionService
}

func NewTemplateVersionController(svc *service.TemplateVersionService) *TemplateVersionController {
	return &TemplateVersionController{svc: svc}
}

func (c *TemplateVersionController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/templates/:id/versions", c.CreateVersion)
	r.GET("/templates/:id/versions", c.GetVersionHistory)
}

func (c *TemplateVersionController) CreateVersion(ctx *gin.Context) {
	templateID, err := parseTemplateIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.TemplateResponse{Code: 400, Message: "无效的模板 ID"})
		return
	}

	var req model.CreateVersionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.TemplateResponse{Code: 400, Message: err.Error()})
		return
	}
	req.TemplateID = templateID

	v, err := c.svc.CreateVersion(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.TemplateResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.TemplateResponse{Code: 200, Message: "版本创建成功", Data: v})
}

func (c *TemplateVersionController) GetVersionHistory(ctx *gin.Context) {
	templateID, err := parseTemplateIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.TemplateResponse{Code: 400, Message: "无效的模板 ID"})
		return
	}

	versions, err := c.svc.GetVersionHistory(templateID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.TemplateResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.TemplateResponse{Code: 200, Message: "ok", Data: versions})
}

func parseVersionIDParam(ctx *gin.Context) (uint, error) {
	idStr := ctx.Param("vid")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}
