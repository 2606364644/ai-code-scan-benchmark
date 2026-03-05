package repository

import (
	"github.com/example/golang-rce-1/internal/app/model"
	"gorm.io/gorm"
)

type ThumbnailRepository struct {
	db *gorm.DB
}

func NewThumbnailRepository(db *gorm.DB) *ThumbnailRepository {
	return &ThumbnailRepository{db: db}
}

func (r *ThumbnailRepository) Create(task *model.ThumbnailTask) error {
	return r.db.Create(task).Error
}

func (r *ThumbnailRepository) FindByID(id uint) (*model.ThumbnailTask, error) {
	var task model.ThumbnailTask
	err := r.db.First(&task, id).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *ThumbnailRepository) FindByTenantID(tenantID string, limit, offset int) ([]model.ThumbnailTask, error) {
	var tasks []model.ThumbnailTask
	err := r.db.Where("tenant_id = ?", tenantID).Order("created_at DESC").Limit(limit).Offset(offset).Find(&tasks).Error
	return tasks, err
}

func (r *ThumbnailRepository) Update(task *model.ThumbnailTask) error {
	return r.db.Save(task).Error
}

func (r *ThumbnailRepository) UpdateStatus(id uint, status string) error {
	return r.db.Model(&model.ThumbnailTask{}).Where("id = ?", id).Update("status", status).Error
}

func (r *ThumbnailRepository) Delete(id uint) error {
	return r.db.Delete(&model.ThumbnailTask{}, id).Error
}

func (r *ThumbnailRepository) CountByTenantID(tenantID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.ThumbnailTask{}).Where("tenant_id = ?", tenantID).Count(&count).Error
	return count, err
}
