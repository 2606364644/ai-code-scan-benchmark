package repository

import (
	"fmt"

	"github.com/example/golang-D-1/internal/app/model"
	"gorm.io/gorm"
)

type EventLogRepository struct {
	db *gorm.DB
}

func NewEventLogRepository(db *gorm.DB) *EventLogRepository {
	return &EventLogRepository{db: db}
}

func (r *EventLogRepository) Create(log *model.EventLog) error {
	return r.db.Create(log).Error
}

func (r *EventLogRepository) FindByID(id uint) (*model.EventLog, error) {
	var log model.EventLog
	if err := r.db.First(&log, id).Error; err != nil {
		return nil, fmt.Errorf("事件日志不存在: %w", err)
	}
	return &log, nil
}

func (r *EventLogRepository) FindByTenantID(tenantID string, limit, offset int) ([]model.EventLog, error) {
	var logs []model.EventLog
	err := r.db.Where("tenant_id = ?", tenantID).
		Order("created_at DESC").
		Limit(limit).Offset(offset).
		Find(&logs).Error
	return logs, err
}

func (r *EventLogRepository) FindByEventType(tenantID, eventType string, limit int) ([]model.EventLog, error) {
	var logs []model.EventLog
	err := r.db.Where("tenant_id = ? AND event_type = ?", tenantID, eventType).
		Order("created_at DESC").
		Limit(limit).
		Find(&logs).Error
	return logs, err
}

func (r *EventLogRepository) Update(log *model.EventLog) error {
	return r.db.Save(log).Error
}

func (r *EventLogRepository) CountByStatus(tenantID, status string) (int64, error) {
	var count int64
	err := r.db.Model(&model.EventLog{}).
		Where("tenant_id = ? AND status = ?", tenantID, status).
		Count(&count).Error
	return count, err
}
