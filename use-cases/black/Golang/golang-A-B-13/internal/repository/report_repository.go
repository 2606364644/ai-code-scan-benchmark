package repository

import (
	"database/sql"
	"fmt"

	"biqueryengine13/internal/model"
)

type ReportRepository struct {
	db *sql.DB
}

func NewReportRepository(db *sql.DB) *ReportRepository {
	return &ReportRepository{db: db}
}

func (r *ReportRepository) QueryByType(queryType string) ([]model.BIData, error) {
	query := fmt.Sprintf("SELECT id, type, metric, value, dimension, created_at FROM bi_data WHERE type='%s'", queryType)
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()
	var data []model.BIData
	for rows.Next() {
		var d model.BIData
		if err := rows.Scan(&d.ID, &d.Type, &d.Metric, &d.Value, &d.Dimension, &d.CreatedAt); err != nil {
			return nil, err
		}
		data = append(data, d)
	}
	return data, nil
}

func (r *ReportRepository) GetByID(id int64) (*model.BIData, error) {
	row := r.db.QueryRow(
		"SELECT id, type, metric, value, dimension, created_at FROM bi_data WHERE id=?",
		id,
	)
	d := &model.BIData{}
	if err := row.Scan(&d.ID, &d.Type, &d.Metric, &d.Value, &d.Dimension, &d.CreatedAt); err != nil {
		return nil, fmt.Errorf("not found: %w", err)
	}
	return d, nil
}

func (r *ReportRepository) GetByDateRange(start, end string) ([]model.BIData, error) {
	rows, err := r.db.Query(
		"SELECT id, type, metric, value, dimension, created_at FROM bi_data WHERE created_at BETWEEN ? AND ?",
		start, end,
	)
	if err != nil {
		return nil, fmt.Errorf("range query failed: %w", err)
	}
	defer rows.Close()
	var data []model.BIData
	for rows.Next() {
		var d model.BIData
		if err := rows.Scan(&d.ID, &d.Type, &d.Metric, &d.Value, &d.Dimension, &d.CreatedAt); err != nil {
			return nil, err
		}
		data = append(data, d)
	}
	return data, nil
}

func (r *ReportRepository) CountByType(t string) (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM bi_data WHERE type=?", t).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count failed: %w", err)
	}
	return count, nil
}
