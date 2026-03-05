package service

import (
	"fmt"

	"behaviorlog10/internal/model"
	"behaviorlog10/internal/repository"
	"behaviorlog10/internal/util"
)

type LogService struct {
	logRepo *repository.LogRepository
}

func NewLogService(logRepo *repository.LogRepository) *LogService {
	return &LogService{logRepo: logRepo}
}

func (s *LogService) ProcessRequest(req *model.LogSearchRequest) (*model.LogSearchResponse, error) {
	switch req.OpType {
	case "search":
		return s.handleSearch(req)
	case "count":
		return s.handleCount(req)
	case "recent":
		return s.handleRecent(req)
	case "export":
		return s.handleExport(req)
	default:
		return nil, fmt.Errorf("unknown op_type: %s", req.OpType)
	}
}

func (s *LogService) handleSearch(req *model.LogSearchRequest) (*model.LogSearchResponse, error) {
	if req.SelectFields == "" {
		req.SelectFields = "id, user_id, action, created_at"
	}

	if !util.ValidateFieldsWithAsterisk(req.SelectFields) {
		return nil, fmt.Errorf("invalid select_fields: %s", req.SelectFields)
	}

	data, err := s.logRepo.SearchLogs(req.SelectFields, req.UserID)
	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}
	return &model.LogSearchResponse{
		Success: true,
		OpType:  "search",
		Data:    data,
		Total:   len(data),
	}, nil
}

func (s *LogService) handleCount(req *model.LogSearchRequest) (*model.LogSearchResponse, error) {
	count, err := s.logRepo.CountByUser(req.UserID)
	if err != nil {
		return nil, fmt.Errorf("count failed: %w", err)
	}
	return &model.LogSearchResponse{
		Success: true,
		OpType:  "count",
		Data:    map[string]interface{}{"count": count},
		Total:   count,
	}, nil
}

func (s *LogService) handleRecent(req *model.LogSearchRequest) (*model.LogSearchResponse, error) {
	logs, err := s.logRepo.GetRecentActions(req.UserID, 20)
	if err != nil {
		return nil, fmt.Errorf("recent failed: %w", err)
	}
	return &model.LogSearchResponse{
		Success: true,
		OpType:  "recent",
		Data:    logs,
		Total:   len(logs),
	}, nil
}

func (s *LogService) handleExport(req *model.LogSearchRequest) (*model.LogSearchResponse, error) {
	logs, err := s.logRepo.GetRecentActions(req.UserID, 1000)
	if err != nil {
		return nil, fmt.Errorf("export failed: %w", err)
	}
	return &model.LogSearchResponse{
		Success: true,
		OpType:  "export",
		Data:    logs,
		Total:   len(logs),
	}, nil
}
