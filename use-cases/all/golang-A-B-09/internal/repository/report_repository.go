package repository

import (
	"database/sql"
	"fmt"
	"time"

	"finquery09/internal/model"
)

type ReportRepository struct {
	db *sql.DB
}

func NewReportRepository(db *sql.DB) *ReportRepository {
	return &ReportRepository{db: db}
}

func (r *ReportRepository) Save(meta *model.ReportMeta) (int64, error) {
	result, err := r.db.Exec(
		"INSERT INTO reports (title, type, created_by, format, row_count, generated_at) VALUES (?, ?, ?, ?, ?, ?)",
		meta.Title, meta.Type, meta.CreatedBy, meta.Format, meta.RowCount, meta.GeneratedAt,
	)
	if err != nil {
		return 0, fmt.Errorf("save report failed: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("get last insert id failed: %w", err)
	}
	return id, nil
}

func (r *ReportRepository) GetByID(id int64) (*model.ReportMeta, error) {
	row := r.db.QueryRow(
		"SELECT id, title, type, created_by, format, row_count, generated_at FROM reports WHERE id=?",
		id,
	)
	meta := &model.ReportMeta{}
	err := row.Scan(&meta.ID, &meta.Title, &meta.Type, &meta.CreatedBy, &meta.Format, &meta.RowCount, &meta.GeneratedAt)
	if err != nil {
		return nil, fmt.Errorf("report not found: %w", err)
	}
	return meta, nil
}

func (r *ReportRepository) ListByUser(userID int64, page, pageSize int) ([]model.ReportMeta, error) {
	rows, err := r.db.Query(
		"SELECT id, title, type, created_by, format, row_count, generated_at FROM reports WHERE created_by=? ORDER BY generated_at DESC LIMIT ? OFFSET ?",
		userID, pageSize, (page-1)*pageSize,
	)
	if err != nil {
		return nil, fmt.Errorf("list reports failed: %w", err)
	}
	defer rows.Close()

	var reports []model.ReportMeta
	for rows.Next() {
		var m model.ReportMeta
		if err := rows.Scan(&m.ID, &m.Title, &m.Type, &m.CreatedBy, &m.Format, &m.RowCount, &m.GeneratedAt); err != nil {
			return nil, err
		}
		reports = append(reports, m)
	}
	return reports, nil
}

func (r *ReportRepository) GetReportData(accountID int64, start, end string) ([]map[string]interface{}, error) {
	rows, err := r.db.Query(
		"SELECT DATE(created_at) as date, type, SUM(amount) as total, COUNT(*) as count FROM transactions WHERE account_id=? AND created_at BETWEEN ? AND ? GROUP BY DATE(created_at), type ORDER BY date",
		accountID, start, end,
	)
	if err != nil {
		return nil, fmt.Errorf("report data query failed: %w", err)
	}
	defer rows.Close()

	var results []map[string]interface{}
	for rows.Next() {
		var date string
		var txType string
		var total float64
		var count int
		if err := rows.Scan(&date, &txType, &total, &count); err != nil {
			return nil, err
		}
		results = append(results, map[string]interface{}{
			"date":  date,
			"type":  txType,
			"total": total,
			"count": count,
		})
	}
	return results, nil
}

func (r *ReportRepository) CleanupOldReports(before time.Time) (int64, error) {
	result, err := r.db.Exec("DELETE FROM reports WHERE generated_at < ?", before)
	if err != nil {
		return 0, fmt.Errorf("cleanup failed: %w", err)
	}
	affected, _ := result.RowsAffected()
	return affected, nil
}
