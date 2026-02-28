package handler

import (
	"net/http"
	"regexp"
	"sqlinjection04/internal/model"
	"sqlinjection04/internal/service"

	"github.com/gin-gonic/gin"
)

// OrderController handles HTTP requests for order operations
// ENTRY POINT: This is where user input enters the system
// INCOMPLETE PROTECTION: Uses regex validation, but patterns have flaws
type OrderController struct {
	orderService *service.OrderService
}

func NewOrderController(orderService *service.OrderService) *OrderController {
	return &OrderController{
		orderService: orderService,
	}
}

// isNumericID validates that an ID looks like a positive integer
// FLAW: Only anchors start with ^, not end with $
// "123 OR 1=1" starts with digits so it passes this check
func isNumericID(id string) bool {
	matched, _ := regexp.MatchString(`^\d+`, id)
	return matched
}

// isSafeCondition checks that a condition does not match obvious injection patterns
// FLAW: Pattern is case-sensitive - "or" is blocked but "OR" is not
// FLAW: Uses regexp.MatchString which checks for presence, not full-string match
func isSafeCondition(condition string) bool {
	// Only blocks lowercase SQL keywords - uppercase bypasses this check
	dangerousPattern := regexp.MustCompile(`(union|select|drop|delete|insert|update|exec|sleep|benchmark)`)
	return !dangerousPattern.MatchString(condition)
}

// isValidIDList checks that IDs look like a comma-separated list of numbers
// FLAW: Regex does not anchor at $ end
// "1,2,3) OR 1=1--" matches ^\d+(,\d+)* at the start and passes
func isValidIDList(ids string) bool {
	matched, _ := regexp.MatchString(`^\d+(,\d+)*`, ids)
	return matched
}

// UpdateOrder handles order update requests
// SOURCE POINT - Validates order_id with regex but leaves fields unchecked
func (oc *OrderController) UpdateOrder(c *gin.Context) {
	var req model.OrderUpdateRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// PARTIAL PROTECTION: Validates order_id format with numeric regex
	// FLAW: "123 OR 1=1" passes because regex only anchors start
	if req.OrderID != "" && !isNumericID(req.OrderID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID format"})
		return
	}

	// VULNERABILITY: req.Fields (both keys and values) are not validated at all
	// Attacker can inject SQL via field names or values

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
// SOURCE POINT - Validates condition with case-sensitive regex
func (oc *OrderController) DeleteOrder(c *gin.Context) {
	condition := c.Query("condition")

	// PARTIAL PROTECTION: Checks condition against lowercase-only danger patterns
	// FLAW: "1=1 OR id>0" passes because "or" appears but pattern only checks lowercase "or"
	// Wait - "or" IS lowercase... but "OR" would bypass it
	// FLAW: "1=1 OR id>0" - "or" is caught, but "1=1 UNION SELECT..." passes via uppercase
	if !isSafeCondition(condition) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Unsafe condition detected"})
		return
	}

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
// SOURCE POINT - Validates IDs with a format regex that is not strict enough
func (oc *OrderController) DeleteMultiple(c *gin.Context) {
	ids := c.Query("ids")

	// PARTIAL PROTECTION: Validates IDs look like comma-separated numbers
	// FLAW: Regex not anchored at end - "1,2,3) OR 1=1--" passes the check
	if !isValidIDList(ids) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID list format"})
		return
	}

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
// SOURCE POINT - Validates field names with regex but not field values
func (oc *OrderController) CreateOrder(c *gin.Context) {
	var req model.OrderCreateRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// PARTIAL PROTECTION: Validates customer_id and quantity look numeric
	// FLAW: Same issue as isNumericID - not anchored at end
	if !isNumericID(req.CustomerID) || !isNumericID(req.Quantity) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid numeric field"})
		return
	}

	// VULNERABILITY: order_number, product_name, status, payment_type are not validated
	// Attacker can inject SQL via these string fields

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
