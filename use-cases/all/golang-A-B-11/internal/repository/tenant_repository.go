package repository

import (
	"database/sql"
	"fmt"

	"permission11/internal/model"
)

type TenantRepository struct {
	db *sql.DB
}

func NewTenantRepository(db *sql.DB) *TenantRepository {
	return &TenantRepository{db: db}
}

func (r *TenantRepository) GetByID(id int64) (*model.Tenant, error) {
	row := r.db.QueryRow(
		"SELECT id, name, code, status, created_at FROM tenants WHERE id=?", id,
	)
	t := &model.Tenant{}
	if err := row.Scan(&t.ID, &t.Name, &t.Code, &t.Status, &t.CreatedAt); err != nil {
		return nil, fmt.Errorf("tenant not found: %w", err)
	}
	return t, nil
}

func (r *TenantRepository) List() ([]model.Tenant, error) {
	rows, err := r.db.Query(
		"SELECT id, name, code, status, created_at FROM tenants WHERE status=1",
	)
	if err != nil {
		return nil, fmt.Errorf("list tenants failed: %w", err)
	}
	defer rows.Close()
	var tenants []model.Tenant
	for rows.Next() {
		var t model.Tenant
		if err := rows.Scan(&t.ID, &t.Name, &t.Code, &t.Status, &t.CreatedAt); err != nil {
			return nil, err
		}
		tenants = append(tenants, t)
	}
	return tenants, nil
}

func (r *TenantRepository) GetRoleSummary(tenantID int64) (*model.TenantRoleSummary, error) {
	row := r.db.QueryRow(`
		SELECT t.id, t.name,
		       COUNT(r.id) as role_count,
		       SUM(CASE WHEN r.status=1 THEN 1 ELSE 0 END) as active_roles
		FROM tenants t LEFT JOIN roles r ON t.id=r.tenant_id
		WHERE t.id=?
		GROUP BY t.id, t.name
	`, tenantID)
	s := &model.TenantRoleSummary{}
	if err := row.Scan(&s.TenantID, &s.TenantName, &s.RoleCount, &s.ActiveRoles); err != nil {
		return nil, fmt.Errorf("summary query failed: %w", err)
	}
	return s, nil
}
