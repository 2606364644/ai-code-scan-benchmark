package repository

import (
	"sqlinjection10/internal/model"

	"gorm.io/gorm"
)

type LogRepository struct {
	db *gorm.DB
}

func NewLogRepository(db *gorm.DB) *LogRepository {
	return &LogRepository{db: db}
}

// QueryLogs queries the specified log table within a date range
// SINK POINT: gorm.Table() receives partially-validated table name
// Despite module being safe, date_suffix can bypass HasPrefix check:
//   module=user, date_suffix=_20240101 UNION SELECT ...
//   -> tableName = "logs_user_20240101 UNION SELECT ..."
func (lr *LogRepository) QueryLogs(tableName, start, end string) ([]model.AuditLog, error) {
	var logs []model.AuditLog

	// VULNERABLE: tableName still contains injection from date_suffix bypass
	query := lr.db.Table(tableName)

	if start != "" && end != "" {
		query = query.Where("created_at BETWEEN ? AND ?", start, end)
	} else if start != "" {
		query = query.Where("created_at >= ?", start)
	} else if end != "" {
		query = query.Where("created_at <= ?", end)
	}

	if err := query.Find(&logs).Error; err != nil {
		return nil, err
	}

	return logs, nil
}
