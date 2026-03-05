package handler

import (
	"net/http"
	"ecommerceproduct02/internal/model"
	"ecommerceproduct02/internal/service"
	"github.com/gin-gonic/gin"
)

type ProductHandler struct { svc *service.ProductService }

func NewProductHandler(svc *service.ProductService) *ProductHandler { return &ProductHandler{svc: svc} }

func (h *ProductHandler) Query(c *gin.Context) {
	var req model.ProductSortRequest
	if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
	resp, err := h.svc.Query(&req)
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	if resp.Success { c.JSON(http.StatusOK, resp) } else { c.JSON(http.StatusBadRequest, resp) }
}

func (h *ProductHandler) Create(c *gin.Context) {
	var req model.ProductCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
	id, err := h.svc.Create(&req)
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusCreated, gin.H{"success": true, "id": id})
}
