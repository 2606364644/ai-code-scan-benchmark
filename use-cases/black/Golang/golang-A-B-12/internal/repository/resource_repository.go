package repository

import (
	"database/sql"
	"fmt"

	"multitenant12/internal/model"
)

type ResourceRepository struct {
	db *sql.DB
}

func NewResourceRepository(db *sql.DB) *ResourceRepository {
	return &ResourceRepository{db: db}
}

func (r *ResourceRepository) ListByTenant(tenantID int64) ([]model.TenantResource, error) {
	rows, err := r.db.Query(
		"SELECT id, tenant_id, name, type, config, is_enabled, created_at FROM tenant_resources WHERE tenant_id=?",
		tenantID,
	)
	if err != nil {
		return nil, fmt.Errorf("list resources failed: %w", err)
	}
	defer rows.Close()
	var resources []model.TenantResource
	for rows.Next() {
		var res model.TenantResource
		if err := rows.Scan(&res.ID, &res.TenantID, &res.Name, &res.Type, &res.Config, &res.IsEnabled, &res.CreatedAt); err != nil {
			return nil, err
		}
		resources = append(resources, res)
	}
	return resources, nil
}

func (r *ResourceRepository) Count(tenantID int64) (int, error) {
	var count int
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM tenant_resources WHERE tenant_id=?",
		tenantID,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count failed: %w", err)
	}
	return count, nil
}
