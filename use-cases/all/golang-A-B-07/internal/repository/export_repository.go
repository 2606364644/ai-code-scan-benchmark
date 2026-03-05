package repository

import (
	"database/sql"
	"fmt"

	"cmstag07/internal/model"
)

type ExportRepository struct {
	db *sql.DB
}

func NewExportRepository(db *sql.DB) *ExportRepository {
	return &ExportRepository{db: db}
}

func (r *ExportRepository) Create(rec *model.ExportRecord) (int64, error) {
	res, err := r.db.Exec(
		"INSERT INTO export_records (operator_id,export_type,params,status) VALUES (?,?,?,'pending')",
		rec.OperatorID, rec.ExportType, rec.Params,
	)
	if err != nil {
		return 0, fmt.Errorf("ExportRepository.Create error: %w", err)
	}
	return res.LastInsertId()
}

func (r *ExportRepository) FindByID(id int64) (*model.ExportRecord, error) {
	var rec model.ExportRecord
	err := r.db.QueryRow(
		"SELECT id,operator_id,export_type,params,file_path,status,created_at FROM export_records WHERE id = ?",
		id,
	).Scan(&rec.ID, &rec.OperatorID, &rec.ExportType, &rec.Params, &rec.FilePath, &rec.Status, &rec.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("ExportRepository.FindByID error: %w", err)
	}
	return &rec, nil
}

func (r *ExportRepository) UpdateStatus(id int64, status, filePath string) error {
	_, err := r.db.Exec(
		"UPDATE export_records SET status = ?, file_path = ? WHERE id = ?",
		status, filePath, id,
	)
	return err
}

func (r *ExportRepository) ListByOperator(operatorID int64) ([]model.ExportRecord, error) {
	rows, err := r.db.Query(
		"SELECT id,operator_id,export_type,params,file_path,status,created_at FROM export_records WHERE operator_id = ? ORDER BY created_at DESC LIMIT 50",
		operatorID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []model.ExportRecord
	for rows.Next() {
		var rec model.ExportRecord
		if err := rows.Scan(&rec.ID, &rec.OperatorID, &rec.ExportType, &rec.Params,
			&rec.FilePath, &rec.Status, &rec.CreatedAt); err != nil {
			return nil, err
		}
		records = append(records, rec)
	}
	return records, rows.Err()
}
