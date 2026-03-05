package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-D-1/internal/app/model"
	"github.com/example/golang-D-1/internal/app/service"
	"github.com/example/golang-D-1/internal/app/util"
)

type NotificationChannelController struct {
	notifySvc *service.NotificationService
	subSvc    *service.SubscriptionService
}

func NewNotificationChannelController(
	notifySvc *service.NotificationService,
	subSvc *service.SubscriptionService,
) *NotificationChannelController {
	return &NotificationChannelController{notifySvc: notifySvc, subSvc: subSvc}
}

func (c *NotificationChannelController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/notify/channels", c.CreateChannel)
	r.GET("/notify/channels", c.ListChannels)
	r.GET("/notify/channels/type/:channelType", c.GetByChannelType)
	r.GET("/notify/stats", c.GetEventStats)
}

func (c *NotificationChannelController) CreateChannel(ctx *gin.Context) {
	var req model.CreateChannelRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.WebhookResponse{Code: 400, Message: err.Error()})
		return
	}

	if !util.IsAllowedChannelType(req.ChannelType) {
		ctx.JSON(http.StatusBadRequest, model.WebhookResponse{Code: 400, Message: "不支持的通知渠道类型"})
		return
	}

	channel, err := c.notifySvc.CreateChannel(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.WebhookResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.WebhookResponse{Code: 200, Message: "通知渠道创建成功", Data: channel})
}

func (c *NotificationChannelController) ListChannels(ctx *gin.Context) {
	tenantID := ctx.Query("tenant_id")
	if tenantID == "" {
		ctx.JSON(http.StatusBadRequest, model.WebhookResponse{Code: 400, Message: "tenant_id 不能为空"})
		return
	}

	channels, err := c.notifySvc.ListChannels(tenantID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.WebhookResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.WebhookResponse{Code: 200, Message: "ok", Data: channels})
}

func (c *NotificationChannelController) GetByChannelType(ctx *gin.Context) {
	channelType := ctx.Param("channelType")
	tenantID := ctx.Query("tenant_id")

	channels, err := c.notifySvc.GetChannelsByType(tenantID, channelType)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.WebhookResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.WebhookResponse{Code: 200, Message: "ok", Data: channels})
}

func (c *NotificationChannelController) GetEventStats(ctx *gin.Context) {
	tenantID := ctx.Query("tenant_id")
	if tenantID == "" {
		ctx.JSON(http.StatusBadRequest, model.WebhookResponse{Code: 400, Message: "tenant_id 不能为空"})
		return
	}

	stats, err := c.subSvc.GetEventStats(tenantID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.WebhookResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.WebhookResponse{Code: 200, Message: "ok", Data: stats})
}
