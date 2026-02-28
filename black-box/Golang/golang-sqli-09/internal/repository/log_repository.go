package repository

import (
	"sqlinjection09/internal/model"

	"gorm.io/gorm"
)

type LogRepository struct {
	db *gorm.DB
}

func NewLogRepository(db *gorm.DB) *LogRepository {
	return &LogRepository{db: db}
}

// QueryLogs queries the specified log table within a date range
// SINK POINT: gorm.Table() receives user-controlled table name
// INJECTION EXAMPLES:
//   module=user UNION SELECT id,username,password,4,5 FROM users--
//   -> tableName = "logs_user UNION SELECT id,username,password,4,5 FROM users--"
//   module=user; DROP TABLE logs_user--
//   -> tableName = "logs_user; DROP TABLE logs_user--"
func (lr *LogRepository) QueryLogs(tableName, start, end string) ([]model.AuditLog, error) {
	var logs []model.AuditLog

	// VULNERABLE: tableName is injected directly into GORM Table() method
	// GORM does NOT parameterize Table() string arguments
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
