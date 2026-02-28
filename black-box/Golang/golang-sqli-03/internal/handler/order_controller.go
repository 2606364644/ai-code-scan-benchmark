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
// SOURCE POINT - Receives order_id, fields, and condition from request body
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

// DeleteOrder handles single order deletion by condition
// SOURCE POINT - Receives condition from query string
// NO VALIDATION: Condition is passed directly to service layer
func (oc *OrderController) DeleteOrder(c *gin.Context) {
	// Get condition from query parameter - NO sanitization
	condition := c.Query("condition")

	// Pass unsanitized condition to service layer
	affected, err := oc.orderService.DeleteOrder(condition)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Order deleted successfully",
		"affected": affected,
	})
}

// DeleteMultiple handles batch order deletion by ID list
// SOURCE POINT - Receives comma-separated IDs from query string
// NO VALIDATION: IDs are passed directly to service layer
func (oc *OrderController) DeleteMultiple(c *gin.Context) {
	// Get IDs from query parameter - NO sanitization
	ids := c.Query("ids")

	// Pass unsanitized IDs to service layer
	affected, err := oc.orderService.DeleteMultiple(ids)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Orders deleted successfully",
		"affected": affected,
	})
}

// CreateOrder handles new order creation
// SOURCE POINT - Receives order data from request body
// NO VALIDATION: All fields are passed directly to service layer
func (oc *OrderController) CreateOrder(c *gin.Context) {
	var req model.OrderCreateRequest

	// Bind JSON body - NO sanitization
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Pass unsanitized input to service layer
	id, err := oc.orderService.CreateOrder(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Order created successfully",
		"order_id": id,
	})
}
