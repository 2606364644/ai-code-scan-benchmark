package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-D-1/internal/app/model"
	"github.com/example/golang-D-1/internal/app/service"
	"github.com/example/golang-D-1/internal/app/util"
)

type EventSubscriptionController struct {
	subSvc        *service.SubscriptionService
	dispatcherSvc *service.EventDispatcherService
}

func NewEventSubscriptionController(
	subSvc *service.SubscriptionService,
	dispatcherSvc *service.EventDispatcherService,
) *EventSubscriptionController {
	return &EventSubscriptionController{subSvc: subSvc, dispatcherSvc: dispatcherSvc}
}

func (c *EventSubscriptionController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/notify/subscriptions", c.CreateSubscription)
	r.GET("/notify/events/logs", c.GetEventLogs)
	r.POST("/notify/events/trigger", c.TriggerEvent)
}

func (c *EventSubscriptionController) CreateSubscription(ctx *gin.Context) {
	var body struct {
		TenantID  string `json:"tenant_id" binding:"required"`
		EventType string `json:"event_type" binding:"required"`
		ChannelID uint   `json:"channel_id" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, model.WebhookResponse{Code: 400, Message: err.Error()})
		return
	}

	if err := util.ValidateEventType(body.EventType); err != nil {
		ctx.JSON(http.StatusBadRequest, model.WebhookResponse{Code: 400, Message: err.Error()})
		return
	}

	sub, err := c.subSvc.CreateSubscription(body.TenantID, body.EventType, body.ChannelID)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.WebhookResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.WebhookResponse{Code: 200, Message: "订阅创建成功", Data: sub})
}

func (c *EventSubscriptionController) GetEventLogs(ctx *gin.Context) {
	tenantID := ctx.Query("tenant_id")
	if tenantID == "" {
		ctx.JSON(http.StatusBadRequest, model.WebhookResponse{Code: 400, Message: "tenant_id 不能为空"})
		return
	}

	limitStr := ctx.DefaultQuery("limit", "20")
	offsetStr := ctx.DefaultQuery("offset", "0")
	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	logs, err := c.dispatcherSvc.GetEventLogs(tenantID, limit, offset)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.WebhookResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.WebhookResponse{Code: 200, Message: "ok", Data: logs})
}

func (c *EventSubscriptionController) TriggerEvent(ctx *gin.Context) {
	var req model.TriggerDispatchRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.WebhookResponse{Code: 400, Message: err.Error()})
		return
	}

	result, err := c.dispatcherSvc.Dispatch(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.WebhookResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.WebhookResponse{Code: 200, Message: "事件分发完成", Data: result})
}
