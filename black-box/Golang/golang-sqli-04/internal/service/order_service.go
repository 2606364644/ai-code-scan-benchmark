package service

import (
	"fmt"
	"sqlinjection04/internal/model"
	"sqlinjection04/internal/repository"
	"strings"
)

// OrderService handles business logic for order operations
// DATA FLOW: Receives input from controller, processes it, passes to repository
// INCOMPLETE PROTECTION: Has some validation but NOT SUFFICIENT
// Filters only basic patterns, can be easily bypassed
type OrderService struct {
	orderRepo *repository.OrderRepository
}

func NewOrderService(orderRepo *repository.OrderRepository) *OrderService {
	return &OrderService{
		orderRepo: orderRepo,
	}
}

// basicSQLFilter applies basic SQL injection filtering
// INCOMPLETE PROTECTION: Only blocks lowercase keywords
// Can be bypassed with: uppercase (SELECT), mixed case (SeLeCt), comments (SEL/**/ECT)
func (os *OrderService) basicSQLFilter(input string) string {
	// Only filters lowercase - INCOMPLETE!
	input = strings.ReplaceAll(input, "union", "")
	input = strings.ReplaceAll(input, "select", "")
	input = strings.ReplaceAll(input, "insert", "")
	// Notice: Missing DELETE, UPDATE, DROP, etc.

	// Only removes double quotes - INCOMPLETE!
	input = strings.ReplaceAll(input, "\"", "")
	// Notice: Missing single quotes, backticks, etc.

	return input
}

// UpdateOrder updates an order with dynamic fields
// INCOMPLETE PROTECTION: Only filters some keywords in values, not in field names
func (os *OrderService) UpdateOrder(req *model.OrderUpdateRequest) (int64, error) {
	// Build SET clause from fields
	var setClauses []string

	for field, value := range req.Fields {
		// VULNERABILITY: No validation on field names!
		// Attacker can inject SQL in field names: "status = 'active' WHERE 1=1--"

		// Only filters the value, not the field - INCOMPLETE!
		filteredValue := os.basicSQLFilter(value)

		setClauses = append(setClauses, fmt.Sprintf("%s = '%s'", field, filteredValue))
	}

	setClause := strings.Join(setClauses, ", ")

	// Build WHERE clause
	whereClause := ""
	if req.OrderID != "" {
		// VULNERABILITY: No validation on OrderID!
		whereClause = "id = " + req.OrderID
	}

	if req.Condition != "" {
		if whereClause != "" {
			whereClause += " AND "
		}
		// Only basic filtering - INCOMPLETE!
		whereClause += os.basicSQLFilter(req.Condition)
	}

	return os.orderRepo.UpdateOrder(setClause, whereClause)
}
