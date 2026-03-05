package handler

import (
	"net/http"
	"hrsearch04/internal/service"
	"github.com/gin-gonic/gin"
)

type DepartmentHandler struct { svc *service.DepartmentService }

func NewDepartmentHandler(svc *service.DepartmentService) *DepartmentHandler { return &DepartmentHandler{svc: svc} }

func (h *DepartmentHandler) List(c *gin.Context) {
	depts, err := h.svc.ListAll()
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusOK, gin.H{"success": true, "data": depts})
}
