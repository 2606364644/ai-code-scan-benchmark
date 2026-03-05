package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-rce-4/internal/app/model"
	"github.com/example/golang-rce-4/internal/app/service"
)

type StyleController struct {
	svc *service.StyleService
}

func NewStyleController(svc *service.StyleService) *StyleController {
	return &StyleController{svc: svc}
}

func (c *StyleController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/quality/style/:taskId/check", c.RunStyleCheck)
	r.GET("/quality/style/:taskId/issues", c.GetStyleIssues)
}

func (c *StyleController) RunStyleCheck(ctx *gin.Context) {
	idStr := ctx.Param("taskId")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.AnalysisResponse{Code: 400, Message: "无效的任务 ID"})
		return
	}

	count, err := c.svc.RunStyleCheck(uint(id))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.AnalysisResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.AnalysisResponse{Code: 200, Message: "风格检查完成", Data: map[string]int{"issue_count": count}})
}

func (c *StyleController) GetStyleIssues(ctx *gin.Context) {
	idStr := ctx.Param("taskId")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.AnalysisResponse{Code: 400, Message: "无效的任务 ID"})
		return
	}

	severity := ctx.Query("severity")
	limitStr := ctx.DefaultQuery("limit", "50")
	offsetStr := ctx.DefaultQuery("offset", "0")
	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)
	if limit <= 0 || limit > 500 {
		limit = 50
	}

	issues, err := c.svc.GetStyleIssues(uint(id), severity, limit, offset)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.AnalysisResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.AnalysisResponse{Code: 200, Message: "ok", Data: issues})
}
