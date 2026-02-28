package handler

import (
	"net/http"
	"sqlinjection09/internal/model"
	"sqlinjection09/internal/service"

	"github.com/gin-gonic/gin"
)

type LogController struct {
	logService *service.LogService
}

func NewLogController(logService *service.LogService) *LogController {
	return &LogController{logService: logService}
}

// QueryLogs handles GET /api/logs/query
// SOURCE: module, start, end query parameters - no validation performed
func (lc *LogController) QueryLogs(c *gin.Context) {
	var req model.LogQueryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Module == "" {
		req.Module = "user"
	}

	// NO VALIDATION - module parameter passed directly, will be concatenated into table name
	logs, err := lc.logService.QueryLogs(req.Module, req.Start, req.End)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":   logs,
		"module": req.Module,
	})
}
