package controller

import (
	"net/http"
	"strconv"

	"github.com/example/golang-D-3/internal/app/model"
	"github.com/example/golang-D-3/internal/app/service"
	"github.com/gin-gonic/gin"
)

type FeedSourceController struct {
	svc *service.FeedService
}

func NewFeedSourceController(svc *service.FeedService) *FeedSourceController {
	return &FeedSourceController{svc: svc}
}

func (c *FeedSourceController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/feeds/sources", c.CreateFeedSource)
	r.GET("/feeds/sources", c.ListFeedSources)
	r.GET("/feeds/sources/:id", c.GetFeedSource)
	r.PUT("/feeds/sources/:id", c.UpdateFeedSource)
	r.DELETE("/feeds/sources/:id", c.DeleteFeedSource)
	r.POST("/feeds/sources/:id/fetch", c.FetchFeed)
	r.GET("/feeds/sources/:id/items", c.GetFeedItems)
}

func (c *FeedSourceController) CreateFeedSource(ctx *gin.Context) {
	var req model.CreateFeedRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.FeedResponse{Code: 400, Message: err.Error()})
		return
	}

	source, err := c.svc.CreateFeedSource(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.FeedResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.FeedResponse{Code: 200, Message: "创建成功", Data: source})
}

func (c *FeedSourceController) ListFeedSources(ctx *gin.Context) {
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

func (c *FeedSourceController) GetFeedSource(ctx *gin.Context) {
	id, err := parseFeedSourceIDParam(ctx)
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

func (c *FeedSourceController) UpdateFeedSource(ctx *gin.Context) {
	id, err := parseFeedSourceIDParam(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.FeedResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	var req model.UpdateFeedRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.FeedResponse{Code: 400, Message: err.Error()})
		return
	}

	source, err := c.svc.UpdateFeedSource(id, &req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.FeedResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.FeedResponse{Code: 200, Message: "更新成功", Data: source})
}

func (c *FeedSourceController) DeleteFeedSource(ctx *gin.Context) {
	id, err := parseFeedSourceIDParam(ctx)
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

func (c *FeedSourceController) FetchFeed(ctx *gin.Context) {
	id, err := parseFeedSourceIDParam(ctx)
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

func (c *FeedSourceController) GetFeedItems(ctx *gin.Context) {
	id, err := parseFeedSourceIDParam(ctx)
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

func parseFeedSourceIDParam(ctx *gin.Context) (uint, error) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}
