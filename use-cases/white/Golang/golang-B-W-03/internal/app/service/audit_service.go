package service

import (
	"fmt"

	"github.com/example/golang-rce-3/internal/app/model"
	"github.com/example/golang-rce-3/internal/app/repository"
	"github.com/example/golang-rce-3/internal/app/util"
)

type AuditService struct {
	logRepo *repository.AuditLogRepository
}

func NewAuditService(logRepo *repository.AuditLogRepository) *AuditService {
	return &AuditService{logRepo: logRepo}
}

func (s *AuditService) LogAction(tenantID, userID, action, resourceType string, resourceID uint, ipAddress, detail string) error {
	if err := util.ValidateAuditAction(action); err != nil {
		return err
	}

	cleanIP := util.SanitizeIPAddress(ipAddress)
	if cleanIP != "" && !util.ValidateIPAddress(cleanIP) {
		return fmt.Errorf("无效的 IP 地址格式: %s", ipAddress)
	}

	log := &model.AuditLog{
		TenantID:     tenantID,
		UserID:       userID,
		Action:       action,
		ResourceID:   resourceID,
		ResourceType: resourceType,
		Detail:       detail,
		IPAddress:    cleanIP,
	}

	if err := s.logRepo.Create(log); err != nil {
		return fmt.Errorf("记录审计日志失败: %w", err)
	}
	return nil
}

func (s *AuditService) GetTenantLogs(tenantID string, limit, offset int) ([]model.AuditLog, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return s.logRepo.FindByTenantID(tenantID, limit, offset)
}
