package handler

import (
	"net/http"
	"hrsearch04/internal/model"
	"hrsearch04/internal/service"
	"github.com/gin-gonic/gin"
)

type EmployeeHandler struct { svc *service.EmployeeService }

func NewEmployeeHandler(svc *service.EmployeeService) *EmployeeHandler { return &EmployeeHandler{svc: svc} }

func (h *EmployeeHandler) Search(c *gin.Context) {
	var req model.EmployeeSearchRequest
	if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
	resp, err := h.svc.Search(&req)
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	if resp.Success { c.JSON(http.StatusOK, resp) } else { c.JSON(http.StatusBadRequest, resp) }
}
