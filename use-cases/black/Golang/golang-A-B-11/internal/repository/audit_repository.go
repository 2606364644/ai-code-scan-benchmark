package repository

import (
	"database/sql"
	"fmt"

	"permission11/internal/model"
)

type AuditRepository struct {
	db *sql.DB
}

func NewAuditRepository(db *sql.DB) *AuditRepository {
	return &AuditRepository{db: db}
}

func (r *AuditRepository) Create(log *model.AuditLog) error {
	_, err := r.db.Exec(
		"INSERT INTO audit_logs (user_id, tenant_id, action, resource, result, ip, created_at) VALUES (?,?,?,?,?,?,NOW())",
		log.UserID, log.TenantID, log.Action, log.Resource, log.Result, log.IP,
	)
	return err
}

func (r *AuditRepository) ListByTenant(tenantID int64, page, pageSize int) ([]model.AuditLog, int64, error) {
	offset := (page - 1) * pageSize
	var total int64
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM audit_logs WHERE tenant_id=?", tenantID,
	).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("count failed: %w", err)
	}
	rows, err := r.db.Query(
		"SELECT id, user_id, tenant_id, action, resource, result, ip, created_at FROM audit_logs WHERE tenant_id=? ORDER BY created_at DESC LIMIT ? OFFSET ?",
		tenantID, pageSize, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()
	var logs []model.AuditLog
	for rows.Next() {
		var l model.AuditLog
		if err := rows.Scan(&l.ID, &l.UserID, &l.TenantID, &l.Action, &l.Resource, &l.Result, &l.IP, &l.CreatedAt); err != nil {
			return nil, 0, err
		}
		logs = append(logs, l)
	}
	return logs, total, nil
}

func (r *AuditRepository) ListByUser(userID int64, page, pageSize int) ([]model.AuditLog, int64, error) {
	offset := (page - 1) * pageSize
	var total int64
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM audit_logs WHERE user_id=?", userID,
	).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("count failed: %w", err)
	}
	rows, err := r.db.Query(
		"SELECT id, user_id, tenant_id, action, resource, result, ip, created_at FROM audit_logs WHERE user_id=? ORDER BY created_at DESC LIMIT ? OFFSET ?",
		userID, pageSize, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()
	var logs []model.AuditLog
	for rows.Next() {
		var l model.AuditLog
		if err := rows.Scan(&l.ID, &l.UserID, &l.TenantID, &l.Action, &l.Resource, &l.Result, &l.IP, &l.CreatedAt); err != nil {
			return nil, 0, err
		}
		logs = append(logs, l)
	}
	return logs, total, nil
}
