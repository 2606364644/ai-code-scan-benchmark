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

// OrderCreateRequest represents order creation parameters
// All fields are raw strings to allow SQL injection testing
type OrderCreateRequest struct {
	OrderNumber string `json:"order_number"`
	CustomerID  string `json:"customer_id"`   // Raw string to allow injection
	ProductName string `json:"product_name"`
	Quantity    string `json:"quantity"`       // Raw string to allow injection
	TotalAmount string `json:"total_amount"`   // Raw string to allow injection
	Status      string `json:"status"`
	PaymentType string `json:"payment_type"`
}
