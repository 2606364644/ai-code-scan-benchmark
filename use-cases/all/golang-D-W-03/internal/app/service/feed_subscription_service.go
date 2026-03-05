package service

import (
	"fmt"

	"github.com/example/golang-D-3/internal/app/model"
	"github.com/example/golang-D-3/internal/app/repository"
	"github.com/example/golang-D-3/internal/app/util"
)

type FeedSubscriptionService struct {
	repo *repository.FeedSubscriptionRepository
}

func NewFeedSubscriptionService(repo *repository.FeedSubscriptionRepository) *FeedSubscriptionService {
	return &FeedSubscriptionService{repo: repo}
}

func (s *FeedSubscriptionService) Subscribe(req *model.CreateSubscriptionRequest) (*model.FeedSubscription, error) {
	sub := &model.FeedSubscription{
		TenantID:    util.SanitizeTenantID(req.TenantID),
		UserID:      req.UserID,
		SourceID:    req.SourceID,
		Status:      model.SubscriptionStatusActive,
		NotifyOnNew: req.NotifyOnNew,
	}

	if err := s.repo.Create(sub); err != nil {
		return nil, fmt.Errorf("创建订阅失败: %w", err)
	}
	return sub, nil
}

func (s *FeedSubscriptionService) GetSubscriptions(userID string) ([]model.FeedSubscription, error) {
	return s.repo.FindByUserID(userID)
}

func (s *FeedSubscriptionService) Unsubscribe(id uint) error {
	return s.repo.Delete(id)
}
