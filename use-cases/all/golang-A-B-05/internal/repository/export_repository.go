package repository

import (
	"database/sql"
	"fmt"

	"analytics05/internal/model"
)

type ExportRepository struct {
	db *sql.DB
}

func NewExportRepository(db *sql.DB) *ExportRepository {
	return &ExportRepository{db: db}
}

func (r *ExportRepository) Create(format, status string) (int64, error) {
	result, err := r.db.Exec(
		"INSERT INTO export_records (format, status, created_at) VALUES (?, ?, NOW())",
		format, status,
	)
	if err != nil {
		return 0, fmt.Errorf("ExportRepository.Create error: %w", err)
	}
	return result.LastInsertId()
}

func (r *ExportRepository) UpdateStatus(id int64, status, filePath, errMsg string) error {
	_, err := r.db.Exec(
		"UPDATE export_records SET status = ?, file_path = ?, error = ?, finished_at = NOW() WHERE id = ?",
		status, filePath, errMsg, id,
	)
	if err != nil {
		return fmt.Errorf("ExportRepository.UpdateStatus error: %w", err)
	}
	return nil
}

func (r *ExportRepository) GetByID(id int64) (*model.ExportRecord, error) {
	rec := &model.ExportRecord{}
	err := r.db.QueryRow(
		"SELECT id, format, status, file_path, created_at, finished_at, error FROM export_records WHERE id = ?",
		id,
	).Scan(&rec.ID, &rec.Format, &rec.Status, &rec.FilePath, &rec.CreatedAt, &rec.FinishedAt, &rec.Error)
	if err != nil {
		return nil, fmt.Errorf("ExportRepository.GetByID error: %w", err)
	}
	return rec, nil
}

func (r *ExportRepository) ListHistory(limit int) ([]*model.ExportRecord, error) {
	rows, err := r.db.Query(
		"SELECT id, format, status, file_path, created_at, finished_at, error FROM export_records ORDER BY created_at DESC LIMIT ?",
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("ExportRepository.ListHistory error: %w", err)
	}
	defer rows.Close()

	var records []*model.ExportRecord
	for rows.Next() {
		rec := &model.ExportRecord{}
		if err := rows.Scan(&rec.ID, &rec.Format, &rec.Status, &rec.FilePath, &rec.CreatedAt, &rec.FinishedAt, &rec.Error); err != nil {
			return nil, err
		}
		records = append(records, rec)
	}
	return records, rows.Err()
}
