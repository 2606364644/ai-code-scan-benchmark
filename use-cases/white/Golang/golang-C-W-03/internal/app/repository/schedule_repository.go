package repository

import (
	"fmt"
	"time"

	"github.com/example/golang-path-traversal-3/internal/app/model"
	"gorm.io/gorm"
)

type AuditScheduleRepository struct {
	db *gorm.DB
}

func NewAuditScheduleRepository(db *gorm.DB) *AuditScheduleRepository {
	return &AuditScheduleRepository{db: db}
}

func (r *AuditScheduleRepository) Create(schedule *model.AuditSchedule) error {
	return r.db.Create(schedule).Error
}

func (r *AuditScheduleRepository) FindByID(id uint) (*model.AuditSchedule, error) {
	var schedule model.AuditSchedule
	if err := r.db.First(&schedule, id).Error; err != nil {
		return nil, fmt.Errorf("调度任务不存在: %w", err)
	}
	return &schedule, nil
}

func (r *AuditScheduleRepository) FindByTenantID(tenantID string) ([]model.AuditSchedule, error) {
	var schedules []model.AuditSchedule
	err := r.db.Where("tenant_id = ? AND status != ?", tenantID, model.ScheduleStatusInactive).
		Order("created_at DESC").
		Find(&schedules).Error
	return schedules, err
}

func (r *AuditScheduleRepository) FindDueSchedules() ([]model.AuditSchedule, error) {
	var schedules []model.AuditSchedule
	now := time.Now()
	err := r.db.Where("status = ? AND (next_run_at IS NULL OR next_run_at <= ?)",
		model.ScheduleStatusActive, now).
		Find(&schedules).Error
	return schedules, err
}

func (r *AuditScheduleRepository) Update(schedule *model.AuditSchedule) error {
	return r.db.Save(schedule).Error
}

func (r *AuditScheduleRepository) Delete(id uint) error {
	return r.db.Delete(&model.AuditSchedule{}, id).Error
}
