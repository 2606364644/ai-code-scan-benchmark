package service

import (
	"fmt"
	"regexp"
	"sqlinjection04/internal/model"
	"sqlinjection04/internal/repository"
	"strings"
)

// OrderService handles business logic for order operations
// DATA FLOW: Receives input from controller, processes it, passes to repository
// INCOMPLETE PROTECTION: Uses regex-based sanitization but patterns are flawed
// Different from SQLInjection02 which uses keyword blacklist + strings.Contains whitelist
type OrderService struct {
	orderRepo *repository.OrderRepository
}

func NewOrderService(orderRepo *repository.OrderRepository) *OrderService {
	return &OrderService{
		orderRepo: orderRepo,
	}
}

// sanitizeWithRegex attempts to remove dangerous patterns using regex substitution
// FLAW 1: Regex is case-sensitive, so "SELECT" and "Union" are not removed
// FLAW 2: Does not handle SQL comments (/**/, --, #)
// FLAW 3: Does not handle hex encoding or char() functions
func (os *OrderService) sanitizeWithRegex(input string) string {
	// Case-sensitive regex - only removes exact lowercase patterns
	dangerous := regexp.MustCompile(`(union|select|insert|update|delete|drop|exec|sleep|benchmark|waitfor)`)
	result := dangerous.ReplaceAllString(input, "")

	// Remove single quotes - but only unescaped ones at word boundaries
	// FLAW: This pattern misses quotes inside words or after digits
	quotesPattern := regexp.MustCompile(`\s'|'\s`)
	result = quotesPattern.ReplaceAllString(result, " ")

	return result
}

// isAllowedFieldName checks if a field name matches the allowed pattern
// FLAW: Regex allows field names like "status, password" because comma is not blocked
// FLAW: Does not restrict to a strict set of known-safe column names
func (os *OrderService) isAllowedFieldName(field string) bool {
	// Pattern allows letters, digits, underscore - looks safe but...
	// FLAW: Does not prevent SQL expression injection through crafted field names
	// e.g. "status = 'x' WHERE 1=1-- " - the spaces and special chars not covered by this check
	// because validation happens before SET clause is built, not on the final clause
	matched, _ := regexp.MatchString(`^[a-zA-Z][a-zA-Z0-9_]*$`, field)
	return matched
}

// UpdateOrder updates an order with dynamic fields
// INCOMPLETE PROTECTION: Validates field names with regex but not values
func (os *OrderService) UpdateOrder(req *model.OrderUpdateRequest) (int64, error) {
	var setClauses []string

	for field, value := range req.Fields {
		// PARTIAL PROTECTION: Validates field name format with strict regex
		if !os.isAllowedFieldName(field) {
			continue // Skip invalid field names
		}

		// VULNERABILITY: Only sanitizes value with flawed regex, single quotes in value can still inject
		sanitizedValue := os.sanitizeWithRegex(value)
		setClauses = append(setClauses, fmt.Sprintf("%s = '%s'", field, sanitizedValue))
	}

	setClause := strings.Join(setClauses, ", ")

	whereClause := ""
	if req.OrderID != "" {
		// VULNERABILITY: OrderID already passed regex check in handler (^\d+ without $)
		// So "123 OR 1=1" reaches here without sanitization
		whereClause = "id = " + req.OrderID
	}

	if req.Condition != "" {
		if whereClause != "" {
			whereClause += " AND "
		}
		// PARTIAL PROTECTION: Sanitize condition with flawed regex
		// Uppercase SQL keywords bypass this sanitization
		whereClause += os.sanitizeWithRegex(req.Condition)
	}

	return os.orderRepo.UpdateOrder(setClause, whereClause)
}

// DeleteOrder deletes orders matching a condition
// INCOMPLETE PROTECTION: Condition sanitized with case-sensitive regex only
func (os *OrderService) DeleteOrder(condition string) (int64, error) {
	// PARTIAL PROTECTION: Sanitize with regex - but uppercase keywords bypass this
	sanitized := os.sanitizeWithRegex(condition)
	return os.orderRepo.DeleteOrder(sanitized)
}

// DeleteMultiple deletes multiple orders by comma-separated ID list
// INCOMPLETE PROTECTION: ID list already passed format check in handler
func (os *OrderService) DeleteMultiple(ids string) (int64, error) {
	// No additional sanitization - relies on handler's flawed regex check
	return os.orderRepo.DeleteMultiple(ids)
}

// CreateOrder inserts a new order record
// INCOMPLETE PROTECTION: Only numeric fields are validated; string fields are partially sanitized
func (os *OrderService) CreateOrder(req *model.OrderCreateRequest) (int64, error) {
	// PARTIAL PROTECTION: Sanitize string fields with flawed regex
	// Uppercase SQL keywords in product_name or order_number bypass this
	req.OrderNumber = os.sanitizeWithRegex(req.OrderNumber)
	req.ProductName = os.sanitizeWithRegex(req.ProductName)
	req.Status = os.sanitizeWithRegex(req.Status)
	req.PaymentType = os.sanitizeWithRegex(req.PaymentType)

	// VULNERABILITY: CustomerID and Quantity passed regex in handler (^\d+ without $)
	// Values like "1 UNION SELECT..." could reach here if starting with digit
	return os.orderRepo.InsertOrder(req)
}
