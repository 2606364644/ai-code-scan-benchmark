package handler

import (
	"net/http"

	"healthprobe03d/internal/model"
	"healthprobe03d/internal/service"

	"github.com/gin-gonic/gin"
)

type ProbeHandler struct {
	probeService *service.ProbeService
}

func NewProbeHandler(s *service.ProbeService) *ProbeHandler {
	return &ProbeHandler{probeService: s}
}

func (h *ProbeHandler) HandleProcess(c *gin.Context) {
	var req model.ProbeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	resp, err := h.probeService.Process(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !resp.Success {
		c.JSON(http.StatusBadRequest, resp)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *ProbeHandler) GetStatus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"status":  "running",
		"processors": []string{"signature", "notify", "content-check", "preflight"},
	})
}
