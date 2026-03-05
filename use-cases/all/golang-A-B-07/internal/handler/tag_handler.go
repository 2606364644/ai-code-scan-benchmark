package handler

import (
	"fmt"
	"net/http"

	"cmstag07/internal/model"
	"cmstag07/internal/service"
	"cmstag07/internal/util"

	"github.com/gin-gonic/gin"
)

type TagHandler struct {
	svc *service.TagService
}

func NewTagHandler(svc *service.TagService) *TagHandler {
	return &TagHandler{svc: svc}
}

func (h *TagHandler) List(c *gin.Context) {
	resp, err := h.svc.ListAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrInternal(err.Error()))
		return
	}
	c.JSON(http.StatusOK, util.SuccessResp(resp))
}

func (h *TagHandler) GetByID(c *gin.Context) {
	var id int64
	if _, err := fmt.Sscanf(c.Param("id"), "%d", &id); err != nil {
		c.JSON(http.StatusBadRequest, util.ErrBadRequest("invalid id"))
		return
	}
	tag, err := h.svc.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, util.ErrNotFound("tag not found"))
		return
	}
	c.JSON(http.StatusOK, util.SuccessResp(tag))
}

func (h *TagHandler) GetByCategory(c *gin.Context) {
	category := c.Query("category")
	if category == "" {
		c.JSON(http.StatusBadRequest, util.ErrBadRequest("category is required"))
		return
	}
	resp, err := h.svc.ListByCategory(category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrInternal(err.Error()))
		return
	}
	c.JSON(http.StatusOK, util.SuccessResp(resp))
}

func (h *TagHandler) GetTree(c *gin.Context) {
	var rootID int64
	if _, err := fmt.Sscanf(c.Param("id"), "%d", &rootID); err != nil {
		c.JSON(http.StatusBadRequest, util.ErrBadRequest("invalid root id"))
		return
	}
	tree, err := h.svc.GetTree(rootID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrInternal(err.Error()))
		return
	}
	c.JSON(http.StatusOK, util.SuccessResp(tree))
}

func (h *TagHandler) CreateTag(c *gin.Context) {
	var req model.TagCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, util.ErrBadRequest(err.Error()))
		return
	}
	id, err := h.svc.CreateTag(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, util.ErrInternal(err.Error()))
		return
	}
	c.JSON(http.StatusOK, util.SuccessResp(gin.H{"id": id}))
}

func (h *TagHandler) GetWithStats(c *gin.Context) {
	var id int64
	if _, err := fmt.Sscanf(c.Param("id"), "%d", &id); err != nil {
		c.JSON(http.StatusBadRequest, util.ErrBadRequest("invalid id"))
		return
	}
	tag, count, err := h.svc.GetTagWithStats(id)
	if err != nil {
		c.JSON(http.StatusNotFound, util.ErrNotFound("tag not found"))
		return
	}
	c.JSON(http.StatusOK, util.SuccessResp(gin.H{"tag": tag, "article_count": count}))
}
