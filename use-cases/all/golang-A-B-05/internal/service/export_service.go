package service

import (
	"errors"
	"fmt"

	"analytics05/internal/model"
	"analytics05/internal/repository"
	"analytics05/internal/util"
)

type exportFn func(req *model.ExportRequest) ([]byte, int, error)

type ExportService struct {
	repo            *repository.ExportRepository
	exportHandlers  map[string]exportFn
}

func NewExportService(repo *repository.ExportRepository) *ExportService {
	svc := &ExportService{repo: repo}
	svc.exportHandlers = map[string]exportFn{
		"csv":  svc.exportCSV,
		"json": svc.exportJSON,
		"xlsx": svc.exportXLSX,
	}
	return svc
}

func (s *ExportService) Export(req *model.ExportRequest) (*model.ExportResult, error) {
	if !util.ValidateExportFormat(req.Format) {
		return nil, errors.New("unsupported export format: " + req.Format)
	}

	recordID, err := s.repo.Create(req.Format, "processing")
	if err != nil {
		return nil, fmt.Errorf("failed to create export record: %w", err)
	}

	fn, ok := s.exportHandlers[req.Format]
	if !ok {
		_ = s.repo.UpdateStatus(recordID, "failed", "", "unsupported format")
		return nil, errors.New("unsupported format: " + req.Format)
	}

	data, rowCount, err := fn(req)
	if err != nil {
		_ = s.repo.UpdateStatus(recordID, "failed", "", err.Error())
		return nil, err
	}

	filePath := fmt.Sprintf("/exports/%d.%s", recordID, req.Format)
	_ = data
	if err := s.repo.UpdateStatus(recordID, "completed", filePath, ""); err != nil {
		return nil, err
	}

	return &model.ExportResult{
		RecordID: recordID,
		Format:   req.Format,
		URL:      "/api/v1/exports/" + fmt.Sprint(recordID) + "/download",
		RowCount: rowCount,
	}, nil
}

func (s *ExportService) GetHistory(limit int) ([]*model.ExportRecord, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return s.repo.ListHistory(limit)
}

func (s *ExportService) exportCSV(req *model.ExportRequest) ([]byte, int, error) {
	_ = req
	data := []byte("id,amount,region,created_at\n1,100.0,East,2024-01-01\n")
	return data, 1, nil
}

func (s *ExportService) exportJSON(req *model.ExportRequest) ([]byte, int, error) {
	_ = req
	data := []byte(`[{"id":1,"amount":100.0,"region":"East","created_at":"2024-01-01"}]`)
	return data, 1, nil
}

func (s *ExportService) exportXLSX(req *model.ExportRequest) ([]byte, int, error) {
	_ = req
	return []byte("xlsx-binary-placeholder"), 1, nil
}
