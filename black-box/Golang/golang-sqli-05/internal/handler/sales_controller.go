package handler

import (
	"net/http"
	"sqlinjection05/internal/model"
	"sqlinjection05/internal/service"

	"github.com/gin-gonic/gin"
)

type SalesController struct {
	salesService *service.SalesService
}

func NewSalesController(salesService *service.SalesService) *SalesController {
	return &SalesController{salesService: salesService}
}

// GetSalesReport handles GET /api/reports/sales
// SOURCE: group_by and having query parameters - no validation performed
func (sc *SalesController) GetSalesReport(c *gin.Context) {
	var req model.SalesReportRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// NO VALIDATION - group_by and having are passed directly without any sanitization
	results, err := sc.salesService.GetSalesReport(req.GroupBy, req.Having)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":     results,
		"group_by": req.GroupBy,
		"having":   req.Having,
	})
}
