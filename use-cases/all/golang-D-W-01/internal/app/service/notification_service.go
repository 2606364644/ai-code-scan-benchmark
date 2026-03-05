package service

import (
	"fmt"
	"strings"

	"github.com/example/golang-D-1/internal/app/model"
	"github.com/example/golang-D-1/internal/app/repository"
	"github.com/example/golang-D-1/internal/app/util"
)

type NotificationService struct {
	channelRepo *repository.NotificationChannelRepository
}

func NewNotificationService(channelRepo *repository.NotificationChannelRepository) *NotificationService {
	return &NotificationService{channelRepo: channelRepo}
}

func (s *NotificationService) CreateChannel(req *model.CreateChannelRequest) (*model.NotificationChannel, error) {
	if !util.IsAllowedChannelType(req.ChannelType) {
		return nil, fmt.Errorf("不支持的通知渠道类型: %s", req.ChannelType)
	}

	channel := &model.NotificationChannel{
		TenantID:    util.SanitizeTenantID(req.TenantID),
		Name:        strings.TrimSpace(req.Name),
		ChannelType: strings.ToLower(req.ChannelType),
		Config:      req.Config,
		Status:      model.ChannelStatusActive,
	}

	if err := s.channelRepo.Create(channel); err != nil {
		return nil, fmt.Errorf("创建通知渠道失败: %w", err)
	}
	return channel, nil
}

func (s *NotificationService) ListChannels(tenantID string) ([]model.NotificationChannel, error) {
	return s.channelRepo.FindByTenantID(util.SanitizeTenantID(tenantID))
}

func (s *NotificationService) GetChannelsByType(tenantID, channelType string) ([]model.NotificationChannel, error) {
	if !util.IsAllowedChannelType(channelType) {
		return nil, fmt.Errorf("不支持的渠道类型: %s", channelType)
	}
	return s.channelRepo.FindByType(util.SanitizeTenantID(tenantID), channelType)
}

func (s *NotificationService) DeleteChannel(id uint) error {
	return s.channelRepo.Delete(id)
}
