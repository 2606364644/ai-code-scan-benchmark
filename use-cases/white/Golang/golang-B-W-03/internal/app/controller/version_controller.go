package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-rce-3/internal/app/model"
	"github.com/example/golang-rce-3/internal/app/service"
)

type VersionController struct {
	svc *service.VersionService
}

func NewVersionController(svc *service.VersionService) *VersionController {
	return &VersionController{svc: svc}
}

func (c *VersionController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/docs/versions", c.CreateVersion)
	r.GET("/docs/:docId/versions", c.GetVersionHistory)
}

func (c *VersionController) CreateVersion(ctx *gin.Context) {
	var req model.CreateVersionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.ArchiveResponse{Code: 400, Message: err.Error()})
		return
	}

	version, err := c.svc.CreateVersion(req.DocumentID)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.ArchiveResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.ArchiveResponse{Code: 200, Message: "版本创建成功", Data: version})
}

func (c *VersionController) GetVersionHistory(ctx *gin.Context) {
	idStr := ctx.Param("docId")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.ArchiveResponse{Code: 400, Message: "无效的文档 ID"})
		return
	}

	versions, err := c.svc.GetVersionHistory(uint(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.ArchiveResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.ArchiveResponse{Code: 200, Message: "ok", Data: versions})
}
