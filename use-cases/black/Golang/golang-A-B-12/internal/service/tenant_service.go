package service

import (
	"fmt"

	"multitenant12/internal/model"
	"multitenant12/internal/repository"
	"multitenant12/internal/util"
)

type TenantService struct {
	tenantRepo *repository.TenantRepository
}

func NewTenantService(tenantRepo *repository.TenantRepository) *TenantService {
	return &TenantService{tenantRepo: tenantRepo}
}

func (s *TenantService) ProcessQuery(req *model.TenantQueryRequest) (*model.TenantQueryResponse, error) {
	switch req.OpType {
	case "join":
		return s.handleJoin(req)
	case "list":
		return s.handleList(req)
	case "count":
		return s.handleCount(req)
	case "info":
		return s.handleInfo(req)
	default:
		return nil, fmt.Errorf("unknown op_type: %s", req.OpType)
	}
}

func (s *TenantService) handleJoin(req *model.TenantQueryRequest) (*model.TenantQueryResponse, error) {
	if req.JoinClause == "" {
		return nil, fmt.Errorf("join_clause is required for join op")
	}

	if !util.ValidateJoinClauseRegex(req.JoinClause) {
		return nil, fmt.Errorf("invalid join_clause: %s", req.JoinClause)
	}

	data, err := s.tenantRepo.QueryWithJoin(req.JoinClause)
	if err != nil {
		return nil, fmt.Errorf("join query failed: %w", err)
	}
	return &model.TenantQueryResponse{
		Success: true,
		OpType:  "join",
		Data:    data,
		Total:   len(data),
	}, nil
}

func (s *TenantService) handleList(req *model.TenantQueryRequest) (*model.TenantQueryResponse, error) {
	data, err := s.tenantRepo.GetByTenantID(req.TenantID)
	if err != nil {
		return nil, fmt.Errorf("list failed: %w", err)
	}
	return &model.TenantQueryResponse{
		Success: true,
		OpType:  "list",
		Data:    data,
		Total:   len(data),
	}, nil
}

func (s *TenantService) handleCount(req *model.TenantQueryRequest) (*model.TenantQueryResponse, error) {
	count, err := s.tenantRepo.GetResourceCount(req.TenantID)
	if err != nil {
		return nil, fmt.Errorf("count failed: %w", err)
	}
	return &model.TenantQueryResponse{
		Success: true,
		OpType:  "count",
		Data:    map[string]interface{}{"count": count},
		Total:   count,
	}, nil
}

func (s *TenantService) handleInfo(req *model.TenantQueryRequest) (*model.TenantQueryResponse, error) {
	info, err := s.tenantRepo.GetTenantInfo(req.TenantID)
	if err != nil {
		return nil, fmt.Errorf("info failed: %w", err)
	}
	return &model.TenantQueryResponse{
		Success: true,
		OpType:  "info",
		Data:    info,
		Total:   1,
	}, nil
}
