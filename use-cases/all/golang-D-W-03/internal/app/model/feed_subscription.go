package model

import "time"

const (
	SubscriptionStatusActive   = "active"
	SubscriptionStatusInactive = "inactive"
)

type FeedSubscription struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	TenantID    string    `gorm:"size:64;not null;index" json:"tenant_id"`
	UserID      string    `gorm:"size:64;not null" json:"user_id"`
	SourceID    uint      `gorm:"not null;index" json:"source_id"`
	Status      string    `gorm:"size:32;default:active" json:"status"`
	NotifyOnNew bool      `gorm:"default:false" json:"notify_on_new"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateSubscriptionRequest struct {
	TenantID    string `json:"tenant_id" binding:"required"`
	UserID      string `json:"user_id" binding:"required"`
	SourceID    uint   `json:"source_id" binding:"required"`
	NotifyOnNew bool   `json:"notify_on_new"`
}
