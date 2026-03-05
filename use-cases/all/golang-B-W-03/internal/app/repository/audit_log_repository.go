package repository

import (
	"github.com/example/golang-rce-3/internal/app/model"
	"gorm.io/gorm"
)

type AuditLogRepository struct {
	db *gorm.DB
}

func NewAuditLogRepository(db *gorm.DB) *AuditLogRepository {
	return &AuditLogRepository{db: db}
}

func (r *AuditLogRepository) Create(log *model.AuditLog) error {
	return r.db.Create(log).Error
}

func (r *AuditLogRepository) FindByTenantID(tenantID string, limit, offset int) ([]model.AuditLog, error) {
	var logs []model.AuditLog
	err := r.db.Where("tenant_id = ?", tenantID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&logs).Error
	return logs, err
}

func (r *AuditLogRepository) FindByResourceID(resourceID uint, resourceType string) ([]model.AuditLog, error) {
	var logs []model.AuditLog
	err := r.db.Where("resource_id = ? AND resource_type = ?", resourceID, resourceType).
		Order("created_at DESC").
		Find(&logs).Error
	return logs, err
}
