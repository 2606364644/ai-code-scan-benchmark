package repository

import (
	"sqlinjection08/internal/model"

	"gorm.io/gorm"
)

type ExportRepository struct {
	db *gorm.DB
}

func NewExportRepository(db *gorm.DB) *ExportRepository {
	return &ExportRepository{db: db}
}

// ExportRecords selects specified fields from export_records table
// SINK POINT: gorm.Select() receives validated-but-unsafe field names
// Despite character-set validation in service layer, sensitive column names pass the regex:
//   fields=password          -> SELECT password FROM export_records
//   fields=id,secret_token   -> SELECT id,secret_token FROM export_records
//   fields=id,ssn,username   -> SELECT id,ssn,username FROM export_records
func (er *ExportRepository) ExportRecords(fields string) ([]map[string]interface{}, error) {
	var results []map[string]interface{}

	// VULNERABLE: even after character validation, sensitive column names reach Select()
	// Character validity (^[a-zA-Z_][a-zA-Z0-9_]*$) does not equal semantic safety
	if err := er.db.Model(&model.ExportRecord{}).Select(fields).Find(&results).Error; err != nil {
		return nil, err
	}

	return results, nil
}
