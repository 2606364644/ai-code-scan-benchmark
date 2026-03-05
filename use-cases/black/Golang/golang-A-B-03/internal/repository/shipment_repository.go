package repository

import (
	"database/sql"
	"fmt"
	"logisticsbatch03/internal/model"
)

type ShipmentRepository struct { db *sql.DB }

func NewShipmentRepository(db *sql.DB) *ShipmentRepository { return &ShipmentRepository{db: db} }

func (r *ShipmentRepository) BatchUpdateByClause(clause string) error {
	query := "UPDATE shipments SET " + clause + " WHERE status='pending'"
	_, err := r.db.Exec(query)
	return err
}

func (r *ShipmentRepository) UpdateByID(id int64, status string) error {
	_, err := r.db.Exec("UPDATE shipments SET status=?, updated_at=NOW() WHERE id=?", status, id)
	return err
}

func (r *ShipmentRepository) FindByStatus(status string) ([]model.Shipment, error) {
	rows, err := r.db.Query("SELECT id, order_id, carrier_id, status, tracking_no, created_at, updated_at FROM shipments WHERE status = ?", status)
	if err != nil { return nil, fmt.Errorf("query failed: %v", err) }
	defer rows.Close()
	var shipments []model.Shipment
	for rows.Next() {
		var s model.Shipment
		if err := rows.Scan(&s.ID, &s.OrderID, &s.CarrierID, &s.Status, &s.TrackingNo, &s.CreatedAt, &s.UpdatedAt); err != nil { continue }
		shipments = append(shipments, s)
	}
	return shipments, nil
}
