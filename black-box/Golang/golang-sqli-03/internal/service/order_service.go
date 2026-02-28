package service

import (
	"fmt"
	"sqlinjection03/internal/model"
	"sqlinjection03/internal/repository"
	"strings"
)

// OrderService handles business logic for order operations
// DATA FLOW: Receives input from controller, processes it, passes to repository
// NO PROTECTION: This layer performs no security validation
type OrderService struct {
	orderRepo *repository.OrderRepository
}

func NewOrderService(orderRepo *repository.OrderRepository) *OrderService {
	return &OrderService{
		orderRepo: orderRepo,
	}
}

// UpdateOrder updates an order with dynamic fields
// PROPAGATION: Passes unsanitized parameters to repository
func (os *OrderService) UpdateOrder(req *model.OrderUpdateRequest) (int64, error) {
	// Build SET clause from fields - NO sanitization
	var setClauses []string

	for field, value := range req.Fields {
		// Direct string concatenation - VULNERABLE
		setClauses = append(setClauses, fmt.Sprintf("%s = '%s'", field, value))
	}

	setClause := strings.Join(setClauses, ", ")

	// Build WHERE clause - NO sanitization
	whereClause := ""
	if req.OrderID != "" {
		// Direct use of OrderID - VULNERABLE
		whereClause = "id = " + req.OrderID
	}

	if req.Condition != "" {
		if whereClause != "" {
			whereClause += " AND "
		}
		// Direct use of Condition - VULNERABLE
		whereClause += req.Condition
	}

	// Pass unsanitized parameters to repository
	return os.orderRepo.UpdateOrder(setClause, whereClause)
}

// DeleteOrder deletes orders matching a condition
// PROPAGATION: Passes unsanitized condition to repository
func (os *OrderService) DeleteOrder(condition string) (int64, error) {
	// Pass unsanitized condition directly to repository - NO VALIDATION
	return os.orderRepo.DeleteOrder(condition)
}

// DeleteMultiple deletes multiple orders by comma-separated ID list
// PROPAGATION: Passes unsanitized IDs to repository
func (os *OrderService) DeleteMultiple(ids string) (int64, error) {
	// Pass unsanitized IDs directly to repository - NO VALIDATION
	return os.orderRepo.DeleteMultiple(ids)
}

// CreateOrder inserts a new order record
// PROPAGATION: Passes unsanitized order data to repository
func (os *OrderService) CreateOrder(req *model.OrderCreateRequest) (int64, error) {
	// Pass unsanitized order data directly to repository - NO VALIDATION
	return os.orderRepo.InsertOrder(req)
}
