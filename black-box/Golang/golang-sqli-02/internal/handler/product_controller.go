package handler

import (
	"net/http"
	"sqlinjection02/internal/service"

	"github.com/gin-gonic/gin"
)

// ProductController handles HTTP requests for product operations
// ENTRY POINT: This is where user input enters the system
type ProductController struct {
	productService *service.ProductService
}

func NewProductController(productService *service.ProductService) *ProductController {
	return &ProductController{
		productService: productService,
	}
}

// ListProducts lists products with sorting
// SOURCE POINT - Receives sortBy parameter from query string
// Passes to service layer which has INCOMPLETE protection
func (pc *ProductController) ListProducts(c *gin.Context) {
	// Get sortBy from query parameter
	sortBy := c.DefaultQuery("sortBy", "id")

	// Pass to service layer - service has filtering but it's bypassable
	products, err := pc.productService.ListProducts(sortBy)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"products": products,
		"count":    len(products),
	})
}
