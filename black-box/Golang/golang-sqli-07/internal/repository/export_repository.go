package repository

import (
	"sqlinjection07/internal/model"

	"gorm.io/gorm"
)

type ExportRepository struct {
	db *gorm.DB
}

func NewExportRepository(db *gorm.DB) *ExportRepository {
	return &ExportRepository{db: db}
}

// ExportRecords selects specified fields from export_records table
// SINK POINT: gorm.Select() receives unsanitized user input directly
// INJECTION EXAMPLES:
//   fields=id,(SELECT GROUP_CONCAT(password) FROM users) as leaked
//   fields=id,username,(SELECT table_name FROM information_schema.tables LIMIT 1) as t
func (er *ExportRepository) ExportRecords(fields string) ([]map[string]interface{}, error) {
	var results []map[string]interface{}

	// VULNERABLE: fields is injected directly into GORM Select() method
	// GORM does NOT parameterize Select() string arguments
	if err := er.db.Model(&model.ExportRecord{}).Select(fields).Find(&results).Error; err != nil {
		return nil, err
	}

	return results, nil
}
