package controller

import (
	"net/http"
	"strconv"

	"github.com/example/golang-D-3/internal/app/model"
	"github.com/example/golang-D-3/internal/app/service"
	"github.com/gin-gonic/gin"
)

type FeedSubscriptionController struct {
	svc *service.FeedSubscriptionService
}

func NewFeedSubscriptionController(svc *service.FeedSubscriptionService) *FeedSubscriptionController {
	return &FeedSubscriptionController{svc: svc}
}

func (c *FeedSubscriptionController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/feeds/subscriptions", c.Subscribe)
	r.GET("/feeds/subscriptions", c.ListSubscriptions)
	r.DELETE("/feeds/subscriptions/:id", c.Unsubscribe)
}

func (c *FeedSubscriptionController) Subscribe(ctx *gin.Context) {
	var req model.CreateSubscriptionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.FeedResponse{Code: 400, Message: err.Error()})
		return
	}

	sub, err := c.svc.Subscribe(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.FeedResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.FeedResponse{Code: 200, Message: "订阅成功", Data: sub})
}

func (c *FeedSubscriptionController) ListSubscriptions(ctx *gin.Context) {
	userID := ctx.Query("user_id")
	if userID == "" {
		ctx.JSON(http.StatusBadRequest, model.FeedResponse{Code: 400, Message: "user_id 不能为空"})
		return
	}

	subs, err := c.svc.GetSubscriptions(userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.FeedResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.FeedResponse{Code: 200, Message: "ok", Data: subs})
}

func (c *FeedSubscriptionController) Unsubscribe(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.FeedResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	if err := c.svc.Unsubscribe(uint(id)); err != nil {
		ctx.JSON(http.StatusInternalServerError, model.FeedResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.FeedResponse{Code: 200, Message: "取消订阅成功"})
}
