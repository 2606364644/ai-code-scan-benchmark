package handler

import (
	"net/http"
	"sqlinjection08/internal/model"
	"sqlinjection08/internal/service"

	"github.com/gin-gonic/gin"
)

type ExportController struct {
	exportService *service.ExportService
}

func NewExportController(exportService *service.ExportService) *ExportController {
	return &ExportController{exportService: exportService}
}

// ExportRecords handles GET /api/export/records
// SOURCE: fields query parameter - forwarded to service for validation
func (ec *ExportController) ExportRecords(c *gin.Context) {
	var req model.ExportRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Fields == "" {
		req.Fields = "id,username,email,department,created_at"
	}

	// Fields forwarded to service where bypassable character validation occurs
	results, err := ec.exportService.ExportRecords(req.Fields)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":   results,
		"fields": req.Fields,
	})
}
