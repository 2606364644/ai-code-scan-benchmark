package repository

import (
	"database/sql"
	"fmt"
	"sqlinjection04/internal/model"
)

// OrderRepository handles database operations for orders
// SINK POINT: This is where SQL UPDATE/DELETE/INSERT queries are executed via db.Exec()
// The protection in upper layers is incomplete, so injection can still reach here
type OrderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{
		db: db,
	}
}

// UpdateOrder executes UPDATE query with dynamic SET and WHERE clauses
// SINK POINT - Still vulnerable because upstream regex protection can be bypassed
func (or *OrderRepository) UpdateOrder(setClause, whereClause string) (int64, error) {
	query := "UPDATE orders SET " + setClause

	if whereClause != "" {
		query += " WHERE " + whereClause
	}

	result, err := or.db.Exec(query)
	if err != nil {
		return 0, fmt.Errorf("update execution failed: %v (SQL: %s)", err, query)
	}

	affected, _ := result.RowsAffected()
	return affected, nil
}

// DeleteOrder executes DELETE query with a condition string
// SINK POINT - Condition may contain injection that bypassed case-sensitive regex
func (or *OrderRepository) DeleteOrder(condition string) (int64, error) {
	query := "DELETE FROM orders WHERE " + condition

	result, err := or.db.Exec(query)
	if err != nil {
		return 0, fmt.Errorf("delete execution failed: %v (SQL: %s)", err, query)
	}

	affected, _ := result.RowsAffected()
	return affected, nil
}

// DeleteMultiple executes DELETE query with an IN clause
// SINK POINT - ID list may contain injection that bypassed unanchored regex
func (or *OrderRepository) DeleteMultiple(ids string) (int64, error) {
	query := "DELETE FROM orders WHERE id IN (" + ids + ")"

	result, err := or.db.Exec(query)
	if err != nil {
		return 0, fmt.Errorf("delete multiple execution failed: %v (SQL: %s)", err, query)
	}

	affected, _ := result.RowsAffected()
	return affected, nil
}

// InsertOrder executes INSERT query with values from request
// SINK POINT - String fields may contain injection that bypassed regex sanitization
func (or *OrderRepository) InsertOrder(req *model.OrderCreateRequest) (int64, error) {
	query := fmt.Sprintf(
		"INSERT INTO orders (order_number, customer_id, product_name, quantity, total_amount, status, payment_type) VALUES ('%s', %s, '%s', %s, %s, '%s', '%s')",
		req.OrderNumber,
		req.CustomerID,
		req.ProductName,
		req.Quantity,
		req.TotalAmount,
		req.Status,
		req.PaymentType,
	)

	result, err := or.db.Exec(query)
	if err != nil {
		return 0, fmt.Errorf("insert execution failed: %v (SQL: %s)", err, query)
	}

	id, _ := result.LastInsertId()
	return id, nil
}
