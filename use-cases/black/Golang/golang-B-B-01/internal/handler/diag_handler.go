package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"netdiag01b/internal/executor"
	"netdiag01b/internal/model"
	"netdiag01b/internal/service"
)

type DiagHandler struct {
	svc *service.DiagService
}

func NewDiagHandler(exec *executor.NetworkExecutor) *DiagHandler {
	return &DiagHandler{svc: service.NewDiagService(exec)}
}

func (h *DiagHandler) RunDiag(c *gin.Context) {
	var req model.DiagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	resp, err := h.svc.Run(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *DiagHandler) GetHistory(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"history": []interface{}{}})
}
