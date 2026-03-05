package handler

import (
	"net/http"
	"strconv"

	"finquery09/internal/model"
	"finquery09/internal/service"

	"github.com/gin-gonic/gin"
)

type FinanceHandler struct {
	financeService *service.FinanceService
}

func NewFinanceHandler(financeService *service.FinanceService) *FinanceHandler {
	return &FinanceHandler{financeService: financeService}
}

func (h *FinanceHandler) Query(c *gin.Context) {
	var req model.FinanceQueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.financeService.ProcessQuery(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *FinanceHandler) GetAccount(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid account id"})
		return
	}

	req := &model.FinanceQueryRequest{
		OpType:    "balance",
		AccountID: id,
	}
	resp, err := h.financeService.ProcessQuery(req)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *FinanceHandler) Summary(c *gin.Context) {
	idStr := c.Query("account_id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid account_id"})
		return
	}

	req := &model.FinanceQueryRequest{
		OpType:    "summary",
		AccountID: id,
	}
	resp, err := h.financeService.ProcessQuery(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *FinanceHandler) Export(c *gin.Context) {
	var req model.ExportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	financeReq := &model.FinanceQueryRequest{
		OpType:    "export",
		AccountID: req.AccountID,
		StartDate: req.StartDate,
		EndDate:   req.EndDate,
		Format:    req.Format,
	}
	resp, err := h.financeService.ProcessQuery(financeReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}
