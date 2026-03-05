package repository

import (
	"github.com/example/golang-rce-4/internal/app/model"
	"gorm.io/gorm"
)

type NotificationRepository struct {
	db *gorm.DB
}

func NewNotificationRepository(db *gorm.DB) *NotificationRepository {
	return &NotificationRepository{db: db}
}

func (r *NotificationRepository) Create(cfg *model.NotificationConfig) error {
	return r.db.Create(cfg).Error
}

func (r *NotificationRepository) FindByID(id uint) (*model.NotificationConfig, error) {
	var cfg model.NotificationConfig
	err := r.db.First(&cfg, id).Error
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (r *NotificationRepository) FindByTenantID(tenantID string) ([]model.NotificationConfig, error) {
	var cfgs []model.NotificationConfig
	err := r.db.Where("tenant_id = ?", tenantID).Order("created_at DESC").Find(&cfgs).Error
	return cfgs, err
}

func (r *NotificationRepository) Update(cfg *model.NotificationConfig) error {
	return r.db.Save(cfg).Error
}

func (r *NotificationRepository) Delete(id uint) error {
	return r.db.Delete(&model.NotificationConfig{}, id).Error
}
