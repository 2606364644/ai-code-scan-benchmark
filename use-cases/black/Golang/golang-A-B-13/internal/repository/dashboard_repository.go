package repository

import (
	"database/sql"
	"fmt"

	"biqueryengine13/internal/model"
)

type DashboardRepository struct {
	db *sql.DB
}

func NewDashboardRepository(db *sql.DB) *DashboardRepository {
	return &DashboardRepository{db: db}
}

func (r *DashboardRepository) GetByID(id int64) (*model.Dashboard, error) {
	row := r.db.QueryRow(
		"SELECT id, name, owner_id, is_public, description, created_at FROM dashboards WHERE id=?",
		id,
	)
	d := &model.Dashboard{}
	if err := row.Scan(&d.ID, &d.Name, &d.OwnerID, &d.IsPublic, &d.Description, &d.CreatedAt); err != nil {
		return nil, fmt.Errorf("dashboard not found: %w", err)
	}
	return d, nil
}

func (r *DashboardRepository) List() ([]model.Dashboard, error) {
	rows, err := r.db.Query(
		"SELECT id, name, owner_id, is_public, description, created_at FROM dashboards WHERE is_public=?",
		true,
	)
	if err != nil {
		return nil, fmt.Errorf("list dashboards failed: %w", err)
	}
	defer rows.Close()
	var dashboards []model.Dashboard
	for rows.Next() {
		var d model.Dashboard
		if err := rows.Scan(&d.ID, &d.Name, &d.OwnerID, &d.IsPublic, &d.Description, &d.CreatedAt); err != nil {
			return nil, err
		}
		dashboards = append(dashboards, d)
	}
	return dashboards, nil
}
