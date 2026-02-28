package service

import (
	"sqlinjection07/internal/repository"
)

type ExportService struct {
	exportRepo *repository.ExportRepository
}

func NewExportService(exportRepo *repository.ExportRepository) *ExportService {
	return &ExportService{exportRepo: exportRepo}
}

// ExportRecords passes fields directly to repository without any protection
// PROPAGATION: no filtering or validation applied
func (es *ExportService) ExportRecords(fields string) ([]map[string]interface{}, error) {
	// NO PROTECTION - fields is passed directly to repository
	return es.exportRepo.ExportRecords(fields)
}
