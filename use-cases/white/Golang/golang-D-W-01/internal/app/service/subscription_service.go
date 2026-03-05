package service

import (
	"fmt"

	"github.com/example/golang-D-1/internal/app/model"
	"github.com/example/golang-D-1/internal/app/repository"
	"github.com/example/golang-D-1/internal/app/util"
	"gorm.io/gorm"
)

type SubscriptionService struct {
	db          *gorm.DB
	channelRepo *repository.NotificationChannelRepository
	eventLogRepo *repository.EventLogRepository
}

func NewSubscriptionService(
	db *gorm.DB,
	channelRepo *repository.NotificationChannelRepository,
	eventLogRepo *repository.EventLogRepository,
) *SubscriptionService {
	return &SubscriptionService{
		db:           db,
		channelRepo:  channelRepo,
		eventLogRepo: eventLogRepo,
	}
}

func (s *SubscriptionService) CreateSubscription(tenantID, eventType string, channelID uint) (*model.EventSubscription, error) {
	if err := util.ValidateEventType(eventType); err != nil {
		return nil, err
	}

	channel, err := s.channelRepo.FindByID(channelID)
	if err != nil {
		return nil, fmt.Errorf("通知渠道不存在: %w", err)
	}
	if channel.TenantID != util.SanitizeTenantID(tenantID) {
		return nil, fmt.Errorf("渠道不属于当前租户")
	}

	sub := &model.EventSubscription{
		TenantID:  util.SanitizeTenantID(tenantID),
		EventType: eventType,
		ChannelID: channelID,
		Status:    "active",
	}
	if err := s.db.Create(sub).Error; err != nil {
		return nil, fmt.Errorf("创建订阅失败: %w", err)
	}
	return sub, nil
}

func (s *SubscriptionService) GetEventStats(tenantID string) (map[string]int64, error) {
	stats := make(map[string]int64)
	for _, status := range []string{
		model.EventLogStatusPending,
		model.EventLogStatusDelivered,
		model.EventLogStatusFailed,
	} {
		count, err := s.eventLogRepo.CountByStatus(util.SanitizeTenantID(tenantID), status)
		if err != nil {
			return nil, err
		}
		stats[status] = count
	}
	return stats, nil
}
