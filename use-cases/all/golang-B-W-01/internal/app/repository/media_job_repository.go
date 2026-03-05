package repository

import (
	"github.com/example/golang-rce-1/internal/app/model"
	"gorm.io/gorm"
)

type MediaJobRepository struct {
	db *gorm.DB
}

func NewMediaJobRepository(db *gorm.DB) *MediaJobRepository {
	return &MediaJobRepository{db: db}
}

func (r *MediaJobRepository) Create(job *model.MediaJob) error {
	return r.db.Create(job).Error
}

func (r *MediaJobRepository) FindByID(id uint) (*model.MediaJob, error) {
	var job model.MediaJob
	err := r.db.First(&job, id).Error
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *MediaJobRepository) FindByTenantID(tenantID string, limit, offset int) ([]model.MediaJob, error) {
	var jobs []model.MediaJob
	err := r.db.Where("tenant_id = ?", tenantID).Order("priority DESC, created_at ASC").Limit(limit).Offset(offset).Find(&jobs).Error
	return jobs, err
}

func (r *MediaJobRepository) FindByTaskType(tenantID, taskType string, limit int) ([]model.MediaJob, error) {
	var jobs []model.MediaJob
	err := r.db.Where("tenant_id = ? AND task_type = ? AND status = ?", tenantID, taskType, model.MediaJobStatusQueued).
		Order("priority DESC, created_at ASC").Limit(limit).Find(&jobs).Error
	return jobs, err
}

func (r *MediaJobRepository) Update(job *model.MediaJob) error {
	return r.db.Save(job).Error
}

func (r *MediaJobRepository) UpdateStatus(id uint, status string) error {
	return r.db.Model(&model.MediaJob{}).Where("id = ?", id).Update("status", status).Error
}

func (r *MediaJobRepository) CountByStatus(tenantID, status string) (int64, error) {
	var count int64
	err := r.db.Model(&model.MediaJob{}).Where("tenant_id = ? AND status = ?", tenantID, status).Count(&count).Error
	return count, err
}
