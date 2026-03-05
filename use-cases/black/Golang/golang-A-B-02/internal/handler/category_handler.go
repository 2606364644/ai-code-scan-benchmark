package handler

import (
	"net/http"
	"ecommerceproduct02/internal/service"
	"github.com/gin-gonic/gin"
)

type CategoryHandler struct { svc *service.CategoryService }

func NewCategoryHandler(svc *service.CategoryService) *CategoryHandler { return &CategoryHandler{svc: svc} }

func (h *CategoryHandler) List(c *gin.Context) {
	cats, err := h.svc.ListAll()
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusOK, gin.H{"success": true, "data": cats})
}
