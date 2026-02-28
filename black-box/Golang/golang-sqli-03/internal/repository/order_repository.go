package repository

import (
	"database/sql"
	"fmt"
	"sqlinjection03/internal/model"
)

// OrderRepository handles database operations for orders
// SINK POINT: This is where SQL UPDATE/DELETE/INSERT queries are executed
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

	// Execute the vulnerable UPDATE query with db.Exec - DIFFERENT SINK POINT!
	result, err := or.db.Exec(query)
	if err != nil {
		return 0, fmt.Errorf("update execution failed: %v (SQL: %s)", err, query)
	}

	affected, _ := result.RowsAffected()
	return affected, nil
}
