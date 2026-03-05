package controller

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-D-3/internal/app/model"
	"github.com/example/golang-D-3/internal/app/service"
	"github.com/example/golang-D-3/internal/app/util"
)

type FeedController struct {
	svc *service.FeedService
}

func NewFeedController(svc *service.FeedService) *FeedController {
	return &FeedController{svc: svc}
}

func (c *FeedController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/feeds", c.CreateFeedSource)
	r.GET("/feeds", c.ListFeedSources)
	r.GET("/feeds/:id", c.GetFeedSource)
	r.PUT("/feeds/:id", c.UpdateFeedSource)
	r.DELETE("/feeds/:id", c.DeleteFeedSource)
	r.POST("/feeds/:id/fetch", c.FetchFeed)
	r.GET("/feeds/:id/items", c.GetFeedItems)
}

func (c *FeedController) CreateFeedSource(ctx *gin.Context) {
	var req model.CreateFeedRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.FeedResponse{Code: 400, Message: err.Error()})
		return
	}

	rawURL := strings.TrimSpace(req.FeedURL)
	ok, reason := util.ValidateFeedURL(rawURL)
	if !ok {
		ctx.JSON(http.StatusBadRequest, model.FeedResponse{Code: 400, Message: "Feed URL 不合法: " + reason})
		return
	}

	source, err := c.svc.CreateFeedSource(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.FeedResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.FeedResponse{Code: 200, Message: "创建成功", Data: source})
}

func (c *FeedController) ListFeedSources(ctx *gin.Context) {
	tenantID := ctx.Query("tenant_id")
	if tenantID == "" {
		ctx.JSON(http.StatusBadRequest, model.FeedResponse{Code: 400, Message: "tenant_id 不能为空"})
		return
	}

	sources, err := c.svc.ListFeedSources(tenantID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.FeedResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.FeedResponse{Code: 200, Message: "ok", Data: sources})
}

func (c *FeedController) GetFeedSource(ctx *gin.Context) {
	id, err := parseFeedIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.FeedResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	source, err := c.svc.GetFeedSource(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, model.FeedResponse{Code: 404, Message: "Feed 源不存在"})
		return
	}
	ctx.JSON(http.StatusOK, model.FeedResponse{Code: 200, Message: "ok", Data: source})
}

func (c *FeedController) UpdateFeedSource(ctx *gin.Context) {
	id, err := parseFeedIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.FeedResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	var req model.UpdateFeedRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.FeedResponse{Code: 400, Message: err.Error()})
		return
	}

	if req.FeedURL != "" {
		rawURL := strings.TrimSpace(req.FeedURL)
		ok, reason := util.ValidateFeedURL(rawURL)
		if !ok {
			ctx.JSON(http.StatusBadRequest, model.FeedResponse{Code: 400, Message: "Feed URL 不合法: " + reason})
			return
		}
	}

	source, err := c.svc.UpdateFeedSource(id, &req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.FeedResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.FeedResponse{Code: 200, Message: "更新成功", Data: source})
}

func (c *FeedController) DeleteFeedSource(ctx *gin.Context) {
	id, err := parseFeedIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.FeedResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	if err := c.svc.DeleteFeedSource(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, model.FeedResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.FeedResponse{Code: 200, Message: "删除成功"})
}

func (c *FeedController) FetchFeed(ctx *gin.Context) {
	id, err := parseFeedIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.FeedResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	count, err := c.svc.FetchFeed(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.FeedResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.FeedResponse{Code: 200, Message: "抓取完成", Data: map[string]int{"new_items": count}})
}

func (c *FeedController) GetFeedItems(ctx *gin.Context) {
	id, err := parseFeedIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.FeedResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	limitStr := ctx.DefaultQuery("limit", "20")
	offsetStr := ctx.DefaultQuery("offset", "0")
	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	items, err := c.svc.GetFeedItems(id, limit, offset)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.FeedResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.FeedResponse{Code: 200, Message: "ok", Data: items})
}

func parseFeedIDParam(ctx *gin.Context) (uint, error) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}
