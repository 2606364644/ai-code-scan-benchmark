package handler

import (
	"net/http"

	"apigateway04d/internal/model"
	"apigateway04d/internal/service"

	"github.com/gin-gonic/gin"
)

type GatewayHandler struct {
	gatewayService *service.GatewayService
}

func NewGatewayHandler(s *service.GatewayService) *GatewayHandler {
	return &GatewayHandler{gatewayService: s}
}

func (h *GatewayHandler) HandleInvoke(c *gin.Context) {
	var req model.GatewayRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	resp, err := h.gatewayService.Invoke(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *GatewayHandler) ListRoutes(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"modules": []string{"forwarder"},
		"methods": []string{"RequestDirect", "RequestWithValidation", "RequestWithRateLimit"},
	})
}
