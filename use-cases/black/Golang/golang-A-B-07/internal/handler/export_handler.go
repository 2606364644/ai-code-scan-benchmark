package handler

import (
	"fmt"
	"net/http"

	"cmstag07/internal/model"
	"cmstag07/internal/service"
	"cmstag07/internal/util"

	"github.com/gin-gonic/gin"
)

type ExportHandler struct {
	svc *service.ExportService
}

func NewExportHandler(svc *service.ExportService) *ExportHandler {
	return &ExportHandler{svc: svc}
}

func (h *ExportHandler) CreateTask(c *gin.Context) {
	operatorIDStr := c.GetHeader("X-Operator-ID")
	var operatorID int64
	if _, err := fmt.Sscanf(operatorIDStr, "%d", &operatorID); err != nil || operatorID <= 0 {
		c.JSON(http.StatusBadRequest, util.ErrBadRequest("invalid X-Operator-ID header"))
		return
	}

	var req model.ExportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, util.ErrBadRequest(err.Error()))
		return
	}

	resp, err := h.svc.CreateExportTask(operatorID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrInternal(err.Error()))
		return
	}

	c.JSON(http.StatusOK, util.SuccessResp(resp))
}

func (h *ExportHandler) GetTask(c *gin.Context) {
	var id int64
	if _, err := fmt.Sscanf(c.Param("id"), "%d", &id); err != nil {
		c.JSON(http.StatusBadRequest, util.ErrBadRequest("invalid task id"))
		return
	}

	resp, err := h.svc.GetTaskStatus(id)
	if err != nil {
		c.JSON(http.StatusNotFound, util.ErrNotFound(err.Error()))
		return
	}

	c.JSON(http.StatusOK, util.SuccessResp(resp))
}

func (h *ExportHandler) ListTasks(c *gin.Context) {
	operatorIDStr := c.GetHeader("X-Operator-ID")
	var operatorID int64
	if _, err := fmt.Sscanf(operatorIDStr, "%d", &operatorID); err != nil || operatorID <= 0 {
		c.JSON(http.StatusBadRequest, util.ErrBadRequest("invalid X-Operator-ID header"))
		return
	}

	records, err := h.svc.ListTasksByOperator(operatorID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrInternal(err.Error()))
		return
	}

	c.JSON(http.StatusOK, util.SuccessResp(gin.H{"tasks": records, "total": len(records)}))
}
