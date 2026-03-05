package service

import (
	"permission11/internal/model"
	"permission11/internal/repository"
	"permission11/internal/util"
)

type AuditService struct {
	auditRepo *repository.AuditRepository
}

func NewAuditService(auditRepo *repository.AuditRepository) *AuditService {
	return &AuditService{auditRepo: auditRepo}
}

func (s *AuditService) RecordAction(userID, tenantID int64, action, resource, result, ip string) error {
	log := &model.AuditLog{
		UserID:   userID,
		TenantID: tenantID,
		Action:   util.TruncateString(action, 128),
		Resource: util.TruncateString(resource, 256),
		Result:   result,
		IP:       ip,
	}
	return s.auditRepo.Create(log)
}

func (s *AuditService) QueryByTenant(query *model.AuditQuery) (*model.AuditLogResponse, error) {
	page := query.Page
	if page <= 0 {
		page = 1
	}
	pageSize := query.PageSize
	if !util.IsValidPageSize(pageSize) {
		pageSize = 20
	}
	logs, total, err := s.auditRepo.ListByTenant(query.TenantID, page, pageSize)
	if err != nil {
		return nil, err
	}
	return &model.AuditLogResponse{
		Total: total,
		Page:  page,
		Data:  logs,
	}, nil
}

func (s *AuditService) QueryByUser(query *model.AuditQuery) (*model.AuditLogResponse, error) {
	page := query.Page
	if page <= 0 {
		page = 1
	}
	pageSize := query.PageSize
	if !util.IsValidPageSize(pageSize) {
		pageSize = 20
	}
	logs, total, err := s.auditRepo.ListByUser(query.UserID, page, pageSize)
	if err != nil {
		return nil, err
	}
	return &model.AuditLogResponse{
		Total: total,
		Page:  page,
		Data:  logs,
	}, nil
}
