package handler

import (
	"net/http"
	"sqlinjection06/internal/model"
	"sqlinjection06/internal/service"

	"github.com/gin-gonic/gin"
)

type SalesController struct {
	salesService *service.SalesService
}

func NewSalesController(salesService *service.SalesService) *SalesController {
	return &SalesController{salesService: salesService}
}

// GetSalesReport handles GET /api/reports/sales
// SOURCE: group_by and having query parameters - passed to service for validation
func (sc *SalesController) GetSalesReport(c *gin.Context) {
	var req model.SalesReportRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Parameters are forwarded to service where bypassable validation occurs
	results, err := sc.salesService.GetSalesReport(req.GroupBy, req.Having)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":     results,
		"group_by": req.GroupBy,
		"having":   req.Having,
	})
}
