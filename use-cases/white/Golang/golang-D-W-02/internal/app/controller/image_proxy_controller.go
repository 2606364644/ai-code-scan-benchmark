package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-D-2/internal/app/model"
	"github.com/example/golang-D-2/internal/app/service"
)

type ImageProxyController struct {
	svc *service.ImageProxyService
}

func NewImageProxyController(svc *service.ImageProxyService) *ImageProxyController {
	return &ImageProxyController{svc: svc}
}

func (c *ImageProxyController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/image-proxies", c.CreateProxyConfig)
	r.GET("/image-proxies", c.ListProxyConfigs)
	r.GET("/image-proxies/:id", c.GetProxyConfig)
	r.PUT("/image-proxies/:id", c.UpdateProxyConfig)
	r.DELETE("/image-proxies/:id", c.DeleteProxyConfig)
	r.POST("/image-proxies/:id/fetch", c.FetchAndCache)
	r.GET("/image-proxies/:id/preview", c.PreviewImage)
}

func (c *ImageProxyController) CreateProxyConfig(ctx *gin.Context) {
	var req model.FetchImageRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.ProxyResponse{Code: 400, Message: err.Error()})
		return
	}

	cfg, err := c.svc.CreateProxyConfig(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.ProxyResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.ProxyResponse{Code: 200, Message: "创建成功", Data: cfg})
}

func (c *ImageProxyController) ListProxyConfigs(ctx *gin.Context) {
	tenantID := ctx.Query("tenant_id")
	if tenantID == "" {
		ctx.JSON(http.StatusBadRequest, model.ProxyResponse{Code: 400, Message: "tenant_id 不能为空"})
		return
	}

	limitStr := ctx.DefaultQuery("limit", "20")
	offsetStr := ctx.DefaultQuery("offset", "0")
	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	cfgs, err := c.svc.ListProxyConfigs(tenantID, limit, offset)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.ProxyResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.ProxyResponse{Code: 200, Message: "ok", Data: cfgs})
}

func (c *ImageProxyController) GetProxyConfig(ctx *gin.Context) {
	id, err := parseIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.ProxyResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	cfg, err := c.svc.GetProxyConfig(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, model.ProxyResponse{Code: 404, Message: "配置不存在"})
		return
	}
	ctx.JSON(http.StatusOK, model.ProxyResponse{Code: 200, Message: "ok", Data: cfg})
}

func (c *ImageProxyController) UpdateProxyConfig(ctx *gin.Context) {
	id, err := parseIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.ProxyResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	var req model.UpdateProxyRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.ProxyResponse{Code: 400, Message: err.Error()})
		return
	}

	cfg, err := c.svc.UpdateProxyConfig(id, &req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.ProxyResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.ProxyResponse{Code: 200, Message: "更新成功", Data: cfg})
}

func (c *ImageProxyController) DeleteProxyConfig(ctx *gin.Context) {
	id, err := parseIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.ProxyResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	if err := c.svc.DeleteProxyConfig(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, model.ProxyResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.ProxyResponse{Code: 200, Message: "删除成功"})
}

func (c *ImageProxyController) FetchAndCache(ctx *gin.Context) {
	id, err := parseIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.ProxyResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	cfg, err := c.svc.FetchAndCache(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.ProxyResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.ProxyResponse{Code: 200, Message: "抓取完成", Data: cfg})
}

func (c *ImageProxyController) PreviewImage(ctx *gin.Context) {
	id, err := parseIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.ProxyResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	cfg, err := c.svc.GetProxyConfig(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, model.ProxyResponse{Code: 404, Message: "配置不存在"})
		return
	}

	if cfg.Status != model.ProxyStatusCached {
		ctx.JSON(http.StatusBadRequest, model.ProxyResponse{Code: 400, Message: "图片尚未缓存"})
		return
	}

	ctx.JSON(http.StatusOK, model.ProxyResponse{Code: 200, Message: "ok", Data: map[string]interface{}{
		"cached_path":  cfg.CachedPath,
		"content_type": cfg.ContentType,
		"size":         cfg.FileSizeBytes,
	}})
}

func parseIDParam(ctx *gin.Context) (uint, error) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}
