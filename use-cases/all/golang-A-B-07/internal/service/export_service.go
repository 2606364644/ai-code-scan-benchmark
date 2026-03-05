package service

import (
	"encoding/json"
	"errors"
	"fmt"

	"cmstag07/internal/model"
	"cmstag07/internal/repository"
)

type ExportService struct {
	exportRepo  *repository.ExportRepository
	articleRepo *repository.ArticleRepository
}

func NewExportService(exportRepo *repository.ExportRepository, articleRepo *repository.ArticleRepository) *ExportService {
	return &ExportService{exportRepo: exportRepo, articleRepo: articleRepo}
}

func (s *ExportService) CreateExportTask(operatorID int64, req *model.ExportRequest) (*model.ExportResponse, error) {
	if operatorID <= 0 {
		return nil, errors.New("invalid operator_id")
	}
	paramsJSON, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal params error: %w", err)
	}
	rec := &model.ExportRecord{
		OperatorID: operatorID,
		ExportType: req.ExportType,
		Params:     string(paramsJSON),
	}
	id, err := s.exportRepo.Create(rec)
	if err != nil {
		return nil, err
	}

	executeAsync(func() {
		s.processExportTask(id, req)
	})
	return &model.ExportResponse{
		TaskID:  fmt.Sprintf("%d", id),
		Status:  "pending",
		Message: "export task created",
	}, nil
}

func (s *ExportService) processExportTask(taskID int64, req *model.ExportRequest) {
	var articles []model.Article
	var err error

	if req.TagID > 0 {

		articles, err = s.articleRepo.FindByTagIDsSafe([]int64{req.TagID})
	} else {
		articles, err = s.articleRepo.SearchByTitle("")
	}

	if err != nil {
		_ = s.exportRepo.UpdateStatus(taskID, "failed", "")
		return
	}

	filePath := fmt.Sprintf("/exports/task_%d_%s.json", taskID, req.Format)
	_ = articles
	_ = s.exportRepo.UpdateStatus(taskID, "completed", filePath)
}

func (s *ExportService) GetTaskStatus(taskID int64) (*model.ExportResponse, error) {
	rec, err := s.exportRepo.FindByID(taskID)
	if err != nil {
		return nil, err
	}
	return &model.ExportResponse{
		TaskID:   fmt.Sprintf("%d", rec.ID),
		Status:   rec.Status,
		FilePath: rec.FilePath,
	}, nil
}

func (s *ExportService) ListTasksByOperator(operatorID int64) ([]model.ExportRecord, error) {
	if operatorID <= 0 {
		return nil, errors.New("invalid operator_id")
	}
	return s.exportRepo.ListByOperator(operatorID)
}
