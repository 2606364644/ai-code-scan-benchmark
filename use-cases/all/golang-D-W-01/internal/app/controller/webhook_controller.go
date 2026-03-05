package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/example/golang-D-1/internal/app/model"
	"github.com/example/golang-D-1/internal/app/service"
)

type WebhookController struct {
	svc *service.WebhookService
}

func NewWebhookController(svc *service.WebhookService) *WebhookController {
	return &WebhookController{svc: svc}
}

func (c *WebhookController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/webhooks", c.CreateWebhook)
	r.GET("/webhooks", c.ListWebhooks)
	r.GET("/webhooks/:id", c.GetWebhook)
	r.PUT("/webhooks/:id", c.UpdateWebhook)
	r.DELETE("/webhooks/:id", c.DeleteWebhook)
	r.POST("/events/trigger", c.TriggerEvent)
	r.GET("/webhooks/:id/deliveries", c.GetDeliveryHistory)
}

func (c *WebhookController) CreateWebhook(ctx *gin.Context) {
	var req model.CreateWebhookRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.WebhookResponse{Code: 400, Message: err.Error()})
		return
	}

	cfg, err := c.svc.CreateWebhook(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.WebhookResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.WebhookResponse{Code: 200, Message: "创建成功", Data: cfg})
}

func (c *WebhookController) ListWebhooks(ctx *gin.Context) {
	tenantID := ctx.Query("tenant_id")
	if tenantID == "" {
		ctx.JSON(http.StatusBadRequest, model.WebhookResponse{Code: 400, Message: "tenant_id 不能为空"})
		return
	}

	cfgs, err := c.svc.ListWebhooks(tenantID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.WebhookResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.WebhookResponse{Code: 200, Message: "ok", Data: cfgs})
}

func (c *WebhookController) GetWebhook(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.WebhookResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	cfg, err := c.svc.GetWebhook(uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, model.WebhookResponse{Code: 404, Message: "Webhook 不存在"})
		return
	}
	ctx.JSON(http.StatusOK, model.WebhookResponse{Code: 200, Message: "ok", Data: cfg})
}

func (c *WebhookController) UpdateWebhook(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.WebhookResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	var req model.UpdateWebhookRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.WebhookResponse{Code: 400, Message: err.Error()})
		return
	}

	cfg, err := c.svc.UpdateWebhook(uint(id), &req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.WebhookResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.WebhookResponse{Code: 200, Message: "更新成功", Data: cfg})
}

func (c *WebhookController) DeleteWebhook(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.WebhookResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	if err := c.svc.DeleteWebhook(uint(id)); err != nil {
		ctx.JSON(http.StatusInternalServerError, model.WebhookResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.WebhookResponse{Code: 200, Message: "删除成功"})
}

func (c *WebhookController) TriggerEvent(ctx *gin.Context) {
	var req model.TriggerEventRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, model.WebhookResponse{Code: 400, Message: err.Error()})
		return
	}

	result, err := c.svc.DispatchEvent(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.WebhookResponse{Code: 400, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.WebhookResponse{Code: 200, Message: "事件已分发", Data: result})
}

func (c *WebhookController) GetDeliveryHistory(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, model.WebhookResponse{Code: 400, Message: "无效的 ID"})
		return
	}

	limitStr := ctx.DefaultQuery("limit", "20")
	offsetStr := ctx.DefaultQuery("offset", "0")
	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	deliveries, err := c.svc.GetDeliveryHistory(uint(id), limit, offset)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, model.WebhookResponse{Code: 500, Message: err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, model.WebhookResponse{Code: 200, Message: "ok", Data: deliveries})
}
