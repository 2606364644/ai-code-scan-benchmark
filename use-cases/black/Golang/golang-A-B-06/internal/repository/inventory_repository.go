package repository

import (
	"database/sql"
	"fmt"

	"inventory06/internal/model"
)

type InventoryRepository struct {
	db *sql.DB
}

func NewInventoryRepository(db *sql.DB) *InventoryRepository {
	return &InventoryRepository{db: db}
}

func (r *InventoryRepository) GroupByField(field string) ([]map[string]interface{}, error) {
	query := "SELECT " + field + ", COUNT(*) as cnt FROM inventory GROUP BY " + field
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("GroupByField error: %w", err)
	}
	defer rows.Close()

	var result []map[string]interface{}
	for rows.Next() {
		var key string
		var cnt int
		if err := rows.Scan(&key, &cnt); err != nil {
			return nil, err
		}
		result = append(result, map[string]interface{}{"key": key, "count": cnt})
	}
	return result, rows.Err()
}

func (r *InventoryRepository) FindByID(id int64) (*model.Inventory, error) {
	var inv model.Inventory
	err := r.db.QueryRow(
		"SELECT id, product_id, warehouse_id, category, quantity, unit FROM inventory WHERE id = ?",
		id,
	).Scan(&inv.ID, &inv.ProductID, &inv.WarehouseID, &inv.Category, &inv.Quantity, &inv.Unit)
	if err != nil {
		return nil, fmt.Errorf("FindByID error: %w", err)
	}
	return &inv, nil
}

func (r *InventoryRepository) CountByWarehouse(warehouseID int64) (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM inventory WHERE warehouse_id = ?", warehouseID).Scan(&count)
	return count, err
}

func (r *InventoryRepository) GetLowStock(threshold int) ([]model.Inventory, error) {
	rows, err := r.db.Query(
		"SELECT id, product_id, warehouse_id, category, quantity, unit FROM inventory WHERE quantity < ? ORDER BY quantity ASC",
		threshold,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []model.Inventory
	for rows.Next() {
		var inv model.Inventory
		if err := rows.Scan(&inv.ID, &inv.ProductID, &inv.WarehouseID, &inv.Category, &inv.Quantity, &inv.Unit); err != nil {
			return nil, err
		}
		result = append(result, inv)
	}
	return result, rows.Err()
}