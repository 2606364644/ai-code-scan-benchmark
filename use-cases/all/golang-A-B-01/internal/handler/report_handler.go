package handler

import (
	"net/http"
	"strconv"
	"crmcontact01/internal/model"
	"crmcontact01/internal/service"
	"github.com/gin-gonic/gin"
)

type ReportHandler struct { svc *service.ReportService }

func NewReportHandler(svc *service.ReportService) *ReportHandler { return &ReportHandler{svc: svc} }

func (h *ReportHandler) Generate(c *gin.Context) {
	var req model.ReportRequest
	if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
	resp, err := h.svc.Generate(&req)
	if err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusOK, resp)
}

func (h *ReportHandler) RecentActivity(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "20")
	limit, err := strconv.Atoi(limitStr)
	if err != nil { limit = 20 }
	records, err := h.svc.GetRecentActivity(limit)
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusOK, gin.H{"success": true, "data": records, "total": len(records)})
}

func (h *ReportHandler) ByCompany(c *gin.Context) {
	data, err := h.svc.GetContactsByCompany()
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}
