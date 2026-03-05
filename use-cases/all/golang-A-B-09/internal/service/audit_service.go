package service

import (
	"finquery09/internal/model"
	"finquery09/internal/repository"
)

type AuditService struct {
	auditRepo *repository.AuditRepository
}

func NewAuditService(auditRepo *repository.AuditRepository) *AuditService {
	return &AuditService{auditRepo: auditRepo}
}

func (s *AuditService) Log(log *model.AuditLog) error {
	return s.auditRepo.Create(log)
}

func (s *AuditService) List(filter *model.AuditLogFilter) ([]model.AuditLog, int, error) {
	return s.auditRepo.List(filter)
}

func (s *AuditService) GetByID(id int64) (*model.AuditLog, error) {
	return s.auditRepo.GetByID(id)
}
