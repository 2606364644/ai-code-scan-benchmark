package repository

import (
	"database/sql"
	"fmt"
	"sqlinjection03/internal/model"
)

// OrderRepository handles database operations for orders
// SINK POINT: This is where SQL UPDATE/DELETE/INSERT queries are executed via db.Exec()
// NO PROTECTION: All queries use direct string concatenation with db.Exec()
type OrderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{
		db: db,
	}
}

// UpdateOrder executes UPDATE query with dynamic SET and WHERE clauses
// SINK POINT - SQL INJECTION VULNERABILITY (db.Exec)
// Different from SQLInjection01 which uses db.Query for SELECT
func (or *OrderRepository) UpdateOrder(setClause, whereClause string) (int64, error) {
	// Build UPDATE query with string concatenation - VULNERABLE!
	query := "UPDATE orders SET " + setClause

	if whereClause != "" {
		// Direct concatenation of WHERE clause - SQL INJECTION!
		query += " WHERE " + whereClause
	}

	// Execute the vulnerable UPDATE query with db.Exec - DIFFERENT SINK POINT from 01!
	result, err := or.db.Exec(query)
	if err != nil {
		return 0, fmt.Errorf("update execution failed: %v (SQL: %s)", err, query)
	}

	affected, _ := result.RowsAffected()
	return affected, nil
}

// DeleteOrder executes DELETE query with a raw condition string
// SINK POINT - SQL INJECTION VULNERABILITY (db.Exec for DELETE)
func (or *OrderRepository) DeleteOrder(condition string) (int64, error) {
	// Direct concatenation of WHERE condition - VULNERABLE!
	query := "DELETE FROM orders WHERE " + condition

	// Execute the vulnerable DELETE query with db.Exec
	result, err := or.db.Exec(query)
	if err != nil {
		return 0, fmt.Errorf("delete execution failed: %v (SQL: %s)", err, query)
	}

	affected, _ := result.RowsAffected()
	return affected, nil
}

// DeleteMultiple executes DELETE query with an IN clause built from raw IDs string
// SINK POINT - SQL INJECTION VULNERABILITY (db.Exec for DELETE with IN clause)
func (or *OrderRepository) DeleteMultiple(ids string) (int64, error) {
	// Direct concatenation into IN clause - VULNERABLE!
	query := "DELETE FROM orders WHERE id IN (" + ids + ")"

	// Execute the vulnerable DELETE query with db.Exec
	result, err := or.db.Exec(query)
	if err != nil {
		return 0, fmt.Errorf("delete multiple execution failed: %v (SQL: %s)", err, query)
	}

	affected, _ := result.RowsAffected()
	return affected, nil
}

// InsertOrder executes INSERT query with values built from request fields
// SINK POINT - SQL INJECTION VULNERABILITY (db.Exec for INSERT)
func (or *OrderRepository) InsertOrder(req *model.OrderCreateRequest) (int64, error) {
	// Direct string concatenation into VALUES clause - VULNERABLE!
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

	// Execute the vulnerable INSERT query with db.Exec
	result, err := or.db.Exec(query)
	if err != nil {
		return 0, fmt.Errorf("insert execution failed: %v (SQL: %s)", err, query)
	}

	id, _ := result.LastInsertId()
	return id, nil
}
