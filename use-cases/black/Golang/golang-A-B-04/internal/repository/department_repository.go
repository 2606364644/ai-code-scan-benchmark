package repository

import (
	"database/sql"
	"hrsearch04/internal/model"
)

type DepartmentRepository struct { db *sql.DB }

func NewDepartmentRepository(db *sql.DB) *DepartmentRepository { return &DepartmentRepository{db: db} }

func (r *DepartmentRepository) ListAll() ([]model.Department, error) {
	rows, err := r.db.Query("SELECT id, name, manager_id, created_at FROM departments ORDER BY name")
	if err != nil { return nil, err }
	defer rows.Close()
	var depts []model.Department
	for rows.Next() {
		var d model.Department
		if err := rows.Scan(&d.ID, &d.Name, &d.ManagerID, &d.CreatedAt); err != nil { continue }
		depts = append(depts, d)
	}
	return depts, nil
}
