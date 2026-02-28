package handler

import (
	"net/http"
	"sqlinjection07/internal/model"
	"sqlinjection07/internal/service"

	"github.com/gin-gonic/gin"
)

type ExportController struct {
	exportService *service.ExportService
}

func NewExportController(exportService *service.ExportService) *ExportController {
	return &ExportController{exportService: exportService}
}

// ExportRecords handles GET /api/export/records
// SOURCE: fields query parameter - no validation performed
func (ec *ExportController) ExportRecords(c *gin.Context) {
	var req model.ExportRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Fields == "" {
		req.Fields = "id,username,email,department,created_at"
	}

	// NO VALIDATION - fields parameter passed directly without sanitization
	results, err := ec.exportService.ExportRecords(req.Fields)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":   results,
		"fields": req.Fields,
	})
}
