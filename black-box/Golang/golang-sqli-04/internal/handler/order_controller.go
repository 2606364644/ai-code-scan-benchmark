package handler

import (
	"net/http"
	"sqlinjection04/internal/model"
	"sqlinjection04/internal/service"
	"strings"

	"github.com/gin-gonic/gin"
)

// OrderController handles HTTP requests for order operations
// ENTRY POINT: This is where user input enters the system
// INCOMPLETE PROTECTION: Has some input validation but NOT SUFFICIENT
type OrderController struct {
	orderService *service.OrderService
}

func NewOrderController(orderService *service.OrderService) *OrderController {
	return &OrderController{
		orderService: orderService,
	}
}

// basicInputValidation performs basic input validation
// INCOMPLETE PROTECTION: Only checks length and some chars
// Misses many SQL injection vectors
func (oc *OrderController) basicInputValidation(input string) bool {
	// INCOMPLETE: Only blocks some special chars
	// Missing: backticks, various encodings, unicode, etc.
	if strings.Contains(input, ";") {
		return false
	}
	if strings.Contains(input, "--") {
		return false
	}
	// Notice: Missing many other SQL injection patterns!
	return true
}

// UpdateOrder handles order update requests
// SOURCE POINT - INCOMPLETE PROTECTION: Only validates condition parameter
func (oc *OrderController) UpdateOrder(c *gin.Context) {
	var req model.OrderUpdateRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// PARTIAL PROTECTION: Only validates condition, not fields or order_id
	if req.Condition != "" && !oc.basicInputValidation(req.Condition) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid condition"})
		return
	}

	// VULNERABILITY: req.Fields and req.OrderID not validated!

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
