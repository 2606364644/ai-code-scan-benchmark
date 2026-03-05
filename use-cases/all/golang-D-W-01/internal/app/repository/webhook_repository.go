package repository

import (
	"github.com/example/golang-D-1/internal/app/model"
	"gorm.io/gorm"
)

type WebhookRepository struct {
	db *gorm.DB
}

func NewWebhookRepository(db *gorm.DB) *WebhookRepository {
	return &WebhookRepository{db: db}
}

func (r *WebhookRepository) Create(cfg *model.WebhookConfig) error {
	return r.db.Create(cfg).Error
}

func (r *WebhookRepository) FindByID(id uint) (*model.WebhookConfig, error) {
	var cfg model.WebhookConfig
	err := r.db.First(&cfg, id).Error
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (r *WebhookRepository) FindByTenantID(tenantID string) ([]model.WebhookConfig, error) {
	var cfgs []model.WebhookConfig
	err := r.db.Where("tenant_id = ? AND status = ?", tenantID, model.WebhookStatusActive).Find(&cfgs).Error
	return cfgs, err
}

func (r *WebhookRepository) FindActiveByEventType(tenantID, eventType string) ([]model.WebhookConfig, error) {
	var cfgs []model.WebhookConfig
	err := r.db.Where("tenant_id = ? AND status = ? AND event_types LIKE ?", tenantID, model.WebhookStatusActive, "%"+eventType+"%").Find(&cfgs).Error
	return cfgs, err
}

func (r *WebhookRepository) Update(cfg *model.WebhookConfig) error {
	return r.db.Save(cfg).Error
}

func (r *WebhookRepository) Delete(id uint) error {
	return r.db.Model(&model.WebhookConfig{}).Where("id = ?", id).Update("status", model.WebhookStatusInactive).Error
}

func (r *WebhookRepository) CountByTenantID(tenantID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.WebhookConfig{}).Where("tenant_id = ? AND status != ?", tenantID, model.WebhookStatusInactive).Count(&count).Error
	return count, err
}

type WebhookDeliveryRepository struct {
	db *gorm.DB
}

func NewWebhookDeliveryRepository(db *gorm.DB) *WebhookDeliveryRepository {
	return &WebhookDeliveryRepository{db: db}
}

func (r *WebhookDeliveryRepository) Create(delivery *model.WebhookDelivery) error {
	return r.db.Create(delivery).Error
}

func (r *WebhookDeliveryRepository) FindByWebhookID(webhookID uint, limit, offset int) ([]model.WebhookDelivery, error) {
	var deliveries []model.WebhookDelivery
	err := r.db.Where("webhook_id = ?", webhookID).Order("created_at DESC").Limit(limit).Offset(offset).Find(&deliveries).Error
	return deliveries, err
}

func (r *WebhookDeliveryRepository) FindByTenantID(tenantID string, limit, offset int) ([]model.WebhookDelivery, error) {
	var deliveries []model.WebhookDelivery
	err := r.db.Where("tenant_id = ?", tenantID).Order("created_at DESC").Limit(limit).Offset(offset).Find(&deliveries).Error
	return deliveries, err
}

func (r *WebhookDeliveryRepository) Update(delivery *model.WebhookDelivery) error {
	return r.db.Save(delivery).Error
}

func (r *WebhookDeliveryRepository) CountByStatus(webhookID uint, status string) (int64, error) {
	var count int64
	err := r.db.Model(&model.WebhookDelivery{}).Where("webhook_id = ? AND status = ?", webhookID, status).Count(&count).Error
	return count, err
}
