package repository

import (
	"database/sql"
	"fmt"
	"hrsearch04/internal/model"
)

type EmployeeRepository struct { db *sql.DB }

func NewEmployeeRepository(db *sql.DB) *EmployeeRepository { return &EmployeeRepository{db: db} }

func (r *EmployeeRepository) FindByDepartmentRaw(dept string) ([]model.Employee, error) {
	query := fmt.Sprintf("SELECT id, name, email, department, position, created_at FROM employees WHERE department='%s'", dept)
	rows, err := r.db.Query(query)
	if err != nil { return nil, fmt.Errorf("department query failed: %v", err) }
	defer rows.Close()
	var employees []model.Employee
	for rows.Next() {
		var e model.Employee
		if err := rows.Scan(&e.ID, &e.Name, &e.Email, &e.Department, &e.Position, &e.CreatedAt); err != nil { continue }
		employees = append(employees, e)
	}
	return employees, nil
}

func (r *EmployeeRepository) FindByName(name string) ([]model.Employee, error) {
	rows, err := r.db.Query("SELECT id, name, email, department, position, created_at FROM employees WHERE name LIKE ?", "%"+name+"%")
	if err != nil { return nil, err }
	defer rows.Close()
	var employees []model.Employee
	for rows.Next() {
		var e model.Employee
		if err := rows.Scan(&e.ID, &e.Name, &e.Email, &e.Department, &e.Position, &e.CreatedAt); err != nil { continue }
		employees = append(employees, e)
	}
	return employees, nil
}

func (r *EmployeeRepository) FindByID(id int64) (*model.Employee, error) {
	var e model.Employee
	err := r.db.QueryRow("SELECT id, name, email, department, position, created_at FROM employees WHERE id = ?", id).Scan(&e.ID, &e.Name, &e.Email, &e.Department, &e.Position, &e.CreatedAt)
	if err != nil { return nil, err }
	return &e, nil
}

func (r *EmployeeRepository) FindByEmail(email string) (*model.Employee, error) {
	var e model.Employee
	err := r.db.QueryRow("SELECT id, name, email, department, position, created_at FROM employees WHERE email = ?", email).Scan(&e.ID, &e.Name, &e.Email, &e.Department, &e.Position, &e.CreatedAt)
	if err != nil { return nil, err }
	return &e, nil
}
