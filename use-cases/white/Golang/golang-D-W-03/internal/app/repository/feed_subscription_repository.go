package repository

import (
	"github.com/example/golang-D-3/internal/app/model"
	"gorm.io/gorm"
)

type FeedSubscriptionRepository struct {
	db *gorm.DB
}

func NewFeedSubscriptionRepository(db *gorm.DB) *FeedSubscriptionRepository {
	return &FeedSubscriptionRepository{db: db}
}

func (r *FeedSubscriptionRepository) Create(sub *model.FeedSubscription) error {
	return r.db.Create(sub).Error
}

func (r *FeedSubscriptionRepository) FindByID(id uint) (*model.FeedSubscription, error) {
	var sub model.FeedSubscription
	if err := r.db.First(&sub, id).Error; err != nil {
		return nil, err
	}
	return &sub, nil
}

func (r *FeedSubscriptionRepository) FindByUserID(userID string) ([]model.FeedSubscription, error) {
	var subs []model.FeedSubscription
	err := r.db.Where("user_id = ? AND status = ?", userID, model.SubscriptionStatusActive).
		Order("created_at DESC").Find(&subs).Error
	return subs, err
}

func (r *FeedSubscriptionRepository) FindBySourceID(sourceID uint) ([]model.FeedSubscription, error) {
	var subs []model.FeedSubscription
	err := r.db.Where("source_id = ? AND status = ?", sourceID, model.SubscriptionStatusActive).
		Find(&subs).Error
	return subs, err
}

func (r *FeedSubscriptionRepository) Delete(id uint) error {
	return r.db.Delete(&model.FeedSubscription{}, id).Error
}
