package repository

import (
	"database/sql"
	"fmt"

	"finquery09/internal/model"
)

type AuditRepository struct {
	db *sql.DB
}

func NewAuditRepository(db *sql.DB) *AuditRepository {
	return &AuditRepository{db: db}
}

func (r *AuditRepository) Create(log *model.AuditLog) error {
	_, err := r.db.Exec(
		"INSERT INTO audit_logs (user_id, action, resource, resource_id, ip_address, user_agent, status_code, detail, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, NOW())",
		log.UserID, log.Action, log.Resource, log.ResourceID, log.IPAddress, log.UserAgent, log.StatusCode, log.Detail,
	)
	if err != nil {
		return fmt.Errorf("create audit log failed: %w", err)
	}
	return nil
}

func (r *AuditRepository) List(filter *model.AuditLogFilter) ([]model.AuditLog, int, error) {
	query := "SELECT id, user_id, action, resource, resource_id, ip_address, user_agent, status_code, detail, created_at FROM audit_logs WHERE 1=1"
	args := []interface{}{}

	if filter.UserID > 0 {
		query += " AND user_id=?"
		args = append(args, filter.UserID)
	}
	if filter.Action != "" {
		query += " AND action=?"
		args = append(args, filter.Action)
	}
	if filter.StartDate != "" {
		query += " AND created_at >= ?"
		args = append(args, filter.StartDate)
	}
	if filter.EndDate != "" {
		query += " AND created_at <= ?"
		args = append(args, filter.EndDate)
	}

	countQuery := "SELECT COUNT(*) FROM (" + query + ") t"
	var total int
	if err := r.db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count query failed: %w", err)
	}

	pageSize := filter.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	page := filter.Page
	if page <= 0 {
		page = 1
	}
	query += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list audit logs failed: %w", err)
	}
	defer rows.Close()

	var logs []model.AuditLog
	for rows.Next() {
		var l model.AuditLog
		if err := rows.Scan(&l.ID, &l.UserID, &l.Action, &l.Resource, &l.ResourceID, &l.IPAddress, &l.UserAgent, &l.StatusCode, &l.Detail, &l.CreatedAt); err != nil {
			return nil, 0, err
		}
		logs = append(logs, l)
	}
	return logs, total, nil
}

func (r *AuditRepository) GetByID(id int64) (*model.AuditLog, error) {
	row := r.db.QueryRow(
		"SELECT id, user_id, action, resource, resource_id, ip_address, user_agent, status_code, detail, created_at FROM audit_logs WHERE id=?",
		id,
	)
	l := &model.AuditLog{}
	err := row.Scan(&l.ID, &l.UserID, &l.Action, &l.Resource, &l.ResourceID, &l.IPAddress, &l.UserAgent, &l.StatusCode, &l.Detail, &l.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("audit log not found")
		}
		return nil, fmt.Errorf("query failed: %w", err)
	}
	return l, nil
}
