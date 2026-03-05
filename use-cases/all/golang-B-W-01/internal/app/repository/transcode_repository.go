package repository

import (
	"github.com/example/golang-rce-1/internal/app/model"
	"gorm.io/gorm"
)

type TranscodeTaskRepository struct {
	db *gorm.DB
}

func NewTranscodeTaskRepository(db *gorm.DB) *TranscodeTaskRepository {
	return &TranscodeTaskRepository{db: db}
}

func (r *TranscodeTaskRepository) Create(task *model.TranscodeTask) error {
	return r.db.Create(task).Error
}

func (r *TranscodeTaskRepository) FindByID(id uint) (*model.TranscodeTask, error) {
	var task model.TranscodeTask
	err := r.db.First(&task, id).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *TranscodeTaskRepository) FindByTenantID(tenantID string, limit, offset int) ([]model.TranscodeTask, error) {
	var tasks []model.TranscodeTask
	err := r.db.Where("tenant_id = ?", tenantID).Order("created_at DESC").Limit(limit).Offset(offset).Find(&tasks).Error
	return tasks, err
}

func (r *TranscodeTaskRepository) FindByStatus(status string, limit int) ([]model.TranscodeTask, error) {
	var tasks []model.TranscodeTask
	err := r.db.Where("status = ?", status).Order("created_at ASC").Limit(limit).Find(&tasks).Error
	return tasks, err
}

func (r *TranscodeTaskRepository) Update(task *model.TranscodeTask) error {
	return r.db.Save(task).Error
}

func (r *TranscodeTaskRepository) UpdateStatus(id uint, status string) error {
	return r.db.Model(&model.TranscodeTask{}).Where("id = ?", id).Update("status", status).Error
}

func (r *TranscodeTaskRepository) Delete(id uint) error {
	return r.db.Delete(&model.TranscodeTask{}, id).Error
}

func (r *TranscodeTaskRepository) CountByTenantID(tenantID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.TranscodeTask{}).Where("tenant_id = ?", tenantID).Count(&count).Error
	return count, err
}

func (r *TranscodeTaskRepository) CountByStatus(tenantID, status string) (int64, error) {
	var count int64
	err := r.db.Model(&model.TranscodeTask{}).Where("tenant_id = ? AND status = ?", tenantID, status).Count(&count).Error
	return count, err
}
