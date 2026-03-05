package handler

import (
	"net/http"

	"cdnproxy01d/internal/model"
	"cdnproxy01d/internal/service"

	"github.com/gin-gonic/gin"
)

type WebhookHandler struct {
	webhookService *service.WebhookService
}

func NewWebhookHandler(ws *service.WebhookService) *WebhookHandler {
	return &WebhookHandler{webhookService: ws}
}

func (h *WebhookHandler) Register(c *gin.Context) {
	var req model.WebhookRegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	cfg, err := h.webhookService.Register(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, model.WebhookRegisterResponse{
		Success:   true,
		WebhookID: cfg.ID,
		Message:   "webhook registered successfully",
	})
}

func (h *WebhookHandler) Revoke(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "webhook id is required"})
		return
	}
	if err := h.webhookService.Revoke(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "webhook revoked",
	})
}

func (h *WebhookHandler) List(c *gin.Context) {
	webhooks := h.webhookService.List()
	c.JSON(http.StatusOK, model.WebhookListResponse{
		Success:  true,
		Total:    len(webhooks),
		Webhooks: derefWebhooks(webhooks),
	})
}

func derefWebhooks(ptrs []*model.WebhookConfig) []model.WebhookConfig {
	out := make([]model.WebhookConfig, len(ptrs))
	for i, p := range ptrs {
		out[i] = *p
	}
	return out
}
