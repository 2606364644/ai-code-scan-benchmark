package repository

import (
	"database/sql"
	"fmt"

	"permission11/internal/model"
)

type RoleRepository struct {
	db *sql.DB
}

func NewRoleRepository(db *sql.DB) *RoleRepository {
	return &RoleRepository{db: db}
}

func (r *RoleRepository) GetByID(id int64) (*model.Role, error) {
	row := r.db.QueryRow(
		"SELECT id, name, type, tenant_id, created_at FROM roles WHERE id=?",
		id,
	)
	role := &model.Role{}
	if err := row.Scan(&role.ID, &role.Name, &role.Type, &role.TenantID, &role.CreatedAt); err != nil {
		return nil, fmt.Errorf("role not found: %w", err)
	}
	return role, nil
}

func (r *RoleRepository) ListByTenant(tenantID int64) ([]model.Role, error) {
	rows, err := r.db.Query(
		"SELECT id, name, type, tenant_id, created_at FROM roles WHERE tenant_id=?",
		tenantID,
	)
	if err != nil {
		return nil, fmt.Errorf("list roles failed: %w", err)
	}
	defer rows.Close()
	var roles []model.Role
	for rows.Next() {
		var role model.Role
		if err := rows.Scan(&role.ID, &role.Name, &role.Type, &role.TenantID, &role.CreatedAt); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	return roles, nil
}

func (r *RoleRepository) List() ([]model.Role, error) {
	rows, err := r.db.Query(
		"SELECT id, name, type, tenant_id, created_at FROM roles",
	)
	if err != nil {
		return nil, fmt.Errorf("list failed: %w", err)
	}
	defer rows.Close()
	var roles []model.Role
	for rows.Next() {
		var role model.Role
		if err := rows.Scan(&role.ID, &role.Name, &role.Type, &role.TenantID, &role.CreatedAt); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	return roles, nil
}
