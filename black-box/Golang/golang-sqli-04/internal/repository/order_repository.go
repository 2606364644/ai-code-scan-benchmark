package repository

import (
	"database/sql"
	"fmt"
)

// OrderRepository handles database operations for orders
// SINK POINT: This is where SQL UPDATE/DELETE/INSERT queries are executed
// PARTIAL PROTECTION: Some basic filtering but NOT SUFFICIENT
// The protection is incomplete and can be bypassed
type OrderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{
		db: db,
	}
}

// UpdateOrder executes UPDATE query with dynamic SET and WHERE clauses
// SINK POINT - STILL VULNERABLE despite basic filtering
// Filters some keywords but misses many attack vectors
func (or *OrderRepository) UpdateOrder(setClause, whereClause string) (int64, error) {
	// Build UPDATE query with string concatenation
	query := "UPDATE orders SET " + setClause

	if whereClause != "" {
		query += " WHERE " + whereClause
	}

	// Execute the UPDATE query with db.Exec
	result, err := or.db.Exec(query)
	if err != nil {
		return 0, fmt.Errorf("update execution failed: %v (SQL: %s)", err, query)
	}

	affected, _ := result.RowsAffected()
	return affected, nil
}
