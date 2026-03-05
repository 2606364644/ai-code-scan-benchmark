package service

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"finquery09/internal/model"
	"finquery09/internal/repository"
	"finquery09/internal/util"
)

type formatterFn func(data []map[string]interface{}) (string, error)

var reportFormatters = map[string]formatterFn{
	"json": formatJSON,
	"csv":  formatCSV,
	"pdf":  formatPDF,
}

type ReportService struct {
	reportRepo *repository.ReportRepository
	cache      *util.MemoryCache
}

func NewReportService(reportRepo *repository.ReportRepository) *ReportService {
	return &ReportService{
		reportRepo: reportRepo,
		cache:      util.NewMemoryCache(),
	}
}

func (s *ReportService) Generate(req *model.ReportRequest, userID int64) (*model.ReportResult, error) {
	cacheKey := fmt.Sprintf("report:%d:%s:%s:%s", req.AccountID, req.Type, req.StartDate, req.EndDate)
	if cached, ok := s.cache.Get(cacheKey); ok {
		if result, ok := cached.(*model.ReportResult); ok {
			return result, nil
		}
	}

	data, err := s.reportRepo.GetReportData(req.AccountID, req.StartDate, req.EndDate)
	if err != nil {
		return nil, fmt.Errorf("report data fetch failed: %w", err)
	}

	format := req.Format
	if format == "" {
		format = "json"
	}

	formatter, ok := reportFormatters[format]
	if !ok {
		return nil, fmt.Errorf("unsupported format: %s", format)
	}
	_, err = formatter(data)
	if err != nil {
		return nil, fmt.Errorf("format conversion failed: %w", err)
	}

	meta := &model.ReportMeta{
		Title:       req.Title,
		Type:        req.Type,
		CreatedBy:   userID,
		Format:      format,
		RowCount:    len(data),
		GeneratedAt: time.Now(),
	}

	id, err := s.reportRepo.Save(meta)
	if err != nil {
		return nil, fmt.Errorf("save report failed: %w", err)
	}
	meta.ID = id

	summary := map[string]interface{}{
		"total_rows":   len(data),
		"generated_at": meta.GeneratedAt,
		"format":       format,
	}

	result := &model.ReportResult{
		Meta:    meta,
		Data:    data,
		Summary: summary,
	}

	s.cache.Set(cacheKey, result, 10*time.Minute)
	return result, nil
}

func (s *ReportService) GetByID(id int64) (*model.ReportMeta, error) {
	return s.reportRepo.GetByID(id)
}

func (s *ReportService) ListByUser(userID int64, page, pageSize int) ([]model.ReportMeta, error) {
	return s.reportRepo.ListByUser(userID, page, pageSize)
}

func formatJSON(data []map[string]interface{}) (string, error) {
	b, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func formatCSV(data []map[string]interface{}) (string, error) {
	if len(data) == 0 {
		return "", nil
	}
	var sb strings.Builder
	keys := make([]string, 0)
	for k := range data[0] {
		keys = append(keys, k)
	}
	sb.WriteString(strings.Join(keys, ",") + "\n")
	for _, row := range data {
		vals := make([]string, 0, len(keys))
		for _, k := range keys {
			vals = append(vals, fmt.Sprintf("%v", row[k]))
		}
		sb.WriteString(strings.Join(vals, ",") + "\n")
	}
	return sb.String(), nil
}

func formatPDF(data []map[string]interface{}) (string, error) {
	return fmt.Sprintf("[PDF] %d rows", len(data)), nil
}
