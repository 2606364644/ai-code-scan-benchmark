package repository

import (
	"database/sql"
	"fmt"

	"inventory06/internal/model"
)

type WarehouseRepository struct {
	db *sql.DB
}

func NewWarehouseRepository(db *sql.DB) *WarehouseRepository {
	return &WarehouseRepository{db: db}
}

func (r *WarehouseRepository) FindByID(id int64) (*model.Warehouse, error) {
	var w model.Warehouse
	err := r.db.QueryRow(
		"SELECT id, name, location, capacity FROM warehouses WHERE id = ?",
		id,
	).Scan(&w.ID, &w.Name, &w.Location, &w.Capacity)
	if err != nil {
		return nil, fmt.Errorf("FindByID error: %w", err)
	}
	return &w, nil
}

func (r *WarehouseRepository) ListAll() ([]model.Warehouse, error) {
	rows, err := r.db.Query("SELECT id, name, location, capacity FROM warehouses ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var warehouses []model.Warehouse
	for rows.Next() {
		var w model.Warehouse
		if err := rows.Scan(&w.ID, &w.Name, &w.Location, &w.Capacity); err != nil {
			return nil, err
		}
		warehouses = append(warehouses, w)
	}
	return warehouses, rows.Err()
}

func (r *WarehouseRepository) GetCapacityUsage(warehouseID int64) (int, error) {
	var usage int
	err := r.db.QueryRow(
		"SELECT COALESCE(SUM(quantity), 0) FROM inventory WHERE warehouse_id = ?",
		warehouseID,
	).Scan(&usage)
	return usage, err
}