package handler

import (
	"net/http"
	"sqlinjection10/internal/model"
	"sqlinjection10/internal/service"

	"github.com/gin-gonic/gin"
)

type LogController struct {
	logService *service.LogService
}

func NewLogController(logService *service.LogService) *LogController {
	return &LogController{logService: logService}
}

// QueryLogs handles GET /api/logs/query
// SOURCE: module, date_suffix, start, end query parameters
func (lc *LogController) QueryLogs(c *gin.Context) {
	var req model.LogQueryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Module == "" {
		req.Module = "user"
	}

	// Parameters forwarded to service where asymmetric validation occurs
	logs, err := lc.logService.QueryLogs(req.Module, req.DateSuffix, req.Start, req.End)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":        logs,
		"module":      req.Module,
		"date_suffix": req.DateSuffix,
	})
}
