package repository

import (
	"database/sql"
	"fmt"

	"multitenant12/internal/model"
)

type TenantRepository struct {
	db *sql.DB
}

func NewTenantRepository(db *sql.DB) *TenantRepository {
	return &TenantRepository{db: db}
}

func (r *TenantRepository) QueryWithJoin(joinClause string) ([]map[string]interface{}, error) {
	query := fmt.Sprintf(
		"SELECT * FROM tenant_data td JOIN tenants t ON td.tenant_id=t.id WHERE %s",
		joinClause,
	)
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("join query failed: %w", err)
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("columns failed: %w", err)
	}

	var results []map[string]interface{}
	for rows.Next() {
		vals := make([]interface{}, len(cols))
		valPtrs := make([]interface{}, len(cols))
		for i := range vals {
			valPtrs[i] = &vals[i]
		}
		if err := rows.Scan(valPtrs...); err != nil {
			return nil, err
		}
		row := make(map[string]interface{})
		for i, col := range cols {
			row[col] = vals[i]
		}
		results = append(results, row)
	}
	return results, nil
}

func (r *TenantRepository) GetByTenantID(tenantID int64) ([]model.TenantData, error) {
	rows, err := r.db.Query(
		"SELECT id, tenant_id, key, value, category, created_at FROM tenant_data WHERE tenant_id=?",
		tenantID,
	)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()
	var data []model.TenantData
	for rows.Next() {
		var d model.TenantData
		if err := rows.Scan(&d.ID, &d.TenantID, &d.Key, &d.Value, &d.Category, &d.CreatedAt); err != nil {
			return nil, err
		}
		data = append(data, d)
	}
	return data, nil
}

func (r *TenantRepository) GetResourceCount(tenantID int64) (int, error) {
	var count int
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM tenant_resources WHERE tenant_id=?",
		tenantID,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count query failed: %w", err)
	}
	return count, nil
}

func (r *TenantRepository) GetTenantInfo(id int64) (*model.TenantData, error) {
	row := r.db.QueryRow(
		"SELECT id, tenant_id, key, value, category, created_at FROM tenant_data WHERE id=?",
		id,
	)
	d := &model.TenantData{}
	if err := row.Scan(&d.ID, &d.TenantID, &d.Key, &d.Value, &d.Category, &d.CreatedAt); err != nil {
		return nil, fmt.Errorf("not found: %w", err)
	}
	return d, nil
}
