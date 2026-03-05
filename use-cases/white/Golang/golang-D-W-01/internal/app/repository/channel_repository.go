package repository

import (
	"fmt"

	"github.com/example/golang-D-1/internal/app/model"
	"gorm.io/gorm"
)

type NotificationChannelRepository struct {
	db *gorm.DB
}

func NewNotificationChannelRepository(db *gorm.DB) *NotificationChannelRepository {
	return &NotificationChannelRepository{db: db}
}

func (r *NotificationChannelRepository) Create(channel *model.NotificationChannel) error {
	return r.db.Create(channel).Error
}

func (r *NotificationChannelRepository) FindByID(id uint) (*model.NotificationChannel, error) {
	var channel model.NotificationChannel
	if err := r.db.First(&channel, id).Error; err != nil {
		return nil, fmt.Errorf("通知渠道不存在: %w", err)
	}
	return &channel, nil
}

func (r *NotificationChannelRepository) FindByTenantID(tenantID string) ([]model.NotificationChannel, error) {
	var channels []model.NotificationChannel
	err := r.db.Where("tenant_id = ? AND status = ?", tenantID, model.ChannelStatusActive).
		Order("created_at DESC").
		Find(&channels).Error
	return channels, err
}

func (r *NotificationChannelRepository) FindByType(tenantID, channelType string) ([]model.NotificationChannel, error) {
	var channels []model.NotificationChannel
	err := r.db.Where("tenant_id = ? AND channel_type = ? AND status = ?",
		tenantID, channelType, model.ChannelStatusActive).
		Find(&channels).Error
	return channels, err
}

func (r *NotificationChannelRepository) Update(channel *model.NotificationChannel) error {
	return r.db.Save(channel).Error
}

func (r *NotificationChannelRepository) Delete(id uint) error {
	return r.db.Delete(&model.NotificationChannel{}, id).Error
}
