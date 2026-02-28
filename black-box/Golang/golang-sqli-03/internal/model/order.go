package model

import "time"

// Order represents an order in the system
type Order struct {
	ID          int       `json:"id"`
	OrderNumber string    `json:"order_number"`
	CustomerID  int       `json:"customer_id"`
	ProductName string    `json:"product_name"`
	Quantity    int       `json:"quantity"`
	TotalAmount float64   `json:"total_amount"`
	Status      string    `json:"status"`
	PaymentType string    `json:"payment_type"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// OrderUpdateRequest represents order update parameters
type OrderUpdateRequest struct {
	OrderID   string            `json:"order_id" form:"order_id"`
	Fields    map[string]string `json:"fields"` // Fields to update
	Condition string            `json:"condition" form:"condition"`
}

// OrderDeleteRequest represents order deletion parameters
type OrderDeleteRequest struct {
	Condition string `json:"condition" form:"condition"`
	Reason    string `json:"reason" form:"reason"`
}

// OrderBatchRequest represents batch operation parameters
type OrderBatchRequest struct {
	Operation string            `json:"operation"` // update, delete, archive
	Filters   map[string]string `json:"filters"`
	Updates   map[string]string `json:"updates"`
}

// OrderStatusRequest represents status change request
type OrderStatusRequest struct {
	OrderIDs  string `json:"order_ids" form:"order_ids"` // Comma-separated IDs
	NewStatus string `json:"new_status" form:"new_status"`
	Condition string `json:"condition" form:"condition"`
}
