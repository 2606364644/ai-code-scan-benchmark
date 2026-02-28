package handler

import (
	"net/http"
	"sqlinjection03/internal/model"
	"sqlinjection03/internal/service"

	"github.com/gin-gonic/gin"
)

// OrderController handles HTTP requests for order operations
// ENTRY POINT: This is where user input enters the system
type OrderController struct {
	orderService *service.OrderService
}

func NewOrderController(orderService *service.OrderService) *OrderController {
	return &OrderController{
		orderService: orderService,
	}
}

// UpdateOrder handles order update requests
// SOURCE POINT - Receives order_id, fields, and condition from request
// NO VALIDATION: Parameters are passed directly to service layer
func (oc *OrderController) UpdateOrder(c *gin.Context) {
	var req model.OrderUpdateRequest

	// Bind JSON body - NO sanitization
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Pass unsanitized input to service layer
	affected, err := oc.orderService.UpdateOrder(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Order updated successfully",
		"affected": affected,
	})
}
