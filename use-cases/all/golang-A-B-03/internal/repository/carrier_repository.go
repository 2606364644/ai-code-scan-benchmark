package repository

import (
	"database/sql"
	"logisticsbatch03/internal/model"
)

type CarrierRepository struct { db *sql.DB }

func NewCarrierRepository(db *sql.DB) *CarrierRepository { return &CarrierRepository{db: db} }

func (r *CarrierRepository) ListAll() ([]model.Carrier, error) {
	rows, err := r.db.Query("SELECT id, name, code, created_at FROM carriers ORDER BY name")
	if err != nil { return nil, err }
	defer rows.Close()
	var carriers []model.Carrier
	for rows.Next() {
		var c model.Carrier
		if err := rows.Scan(&c.ID, &c.Name, &c.Code, &c.CreatedAt); err != nil { continue }
		carriers = append(carriers, c)
	}
	return carriers, nil
}
