package repository

import (
	"database/sql"
	"fmt"

	"permission11/internal/model"
)

type PermissionRepository struct {
	db *sql.DB
}

func NewPermissionRepository(db *sql.DB) *PermissionRepository {
	return &PermissionRepository{db: db}
}

func (r *PermissionRepository) FilterByType(joinType string) ([]model.Permission, error) {
	query := fmt.Sprintf("SELECT p.* FROM permissions p JOIN roles r ON p.role_id=r.id WHERE r.type='%s'", joinType)
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("filter query failed: %w", err)
	}
	defer rows.Close()
	var perms []model.Permission
	for rows.Next() {
		var p model.Permission
		if err := rows.Scan(&p.ID, &p.RoleID, &p.Resource, &p.Action, &p.Granted, &p.CreatedAt); err != nil {
			return nil, err
		}
		perms = append(perms, p)
	}
	return perms, nil
}

func (r *PermissionRepository) GetByID(id int64) (*model.Permission, error) {
	row := r.db.QueryRow(
		"SELECT id, role_id, resource, action, granted, created_at FROM permissions WHERE id=?",
		id,
	)
	p := &model.Permission{}
	if err := row.Scan(&p.ID, &p.RoleID, &p.Resource, &p.Action, &p.Granted, &p.CreatedAt); err != nil {
		return nil, fmt.Errorf("permission not found: %w", err)
	}
	return p, nil
}

func (r *PermissionRepository) GetByRoleID(roleID int64) ([]model.Permission, error) {
	rows, err := r.db.Query(
		"SELECT id, role_id, resource, action, granted, created_at FROM permissions WHERE role_id=?",
		roleID,
	)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()
	var perms []model.Permission
	for rows.Next() {
		var p model.Permission
		if err := rows.Scan(&p.ID, &p.RoleID, &p.Resource, &p.Action, &p.Granted, &p.CreatedAt); err != nil {
			return nil, err
		}
		perms = append(perms, p)
	}
	return perms, nil
}

func (r *PermissionRepository) CountByType(roleType string) (int, error) {
	var count int
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM permissions p JOIN roles r ON p.role_id=r.id WHERE r.type=?",
		roleType,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count query failed: %w", err)
	}
	return count, nil
}
