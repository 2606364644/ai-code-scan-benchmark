package model

import "time"

const (
	NotifyTypeEmail   = "email"
	NotifyTypeWebhook = "webhook"
	NotifyTypeSlack   = "slack"
)

var AllowedNotifyTypes = map[string]bool{
	"email":   true,
	"webhook": true,
	"slack":   true,
}

type NotificationConfig struct {
	ID         uint      `gorm:"primarykey" json:"id"`
	TenantID   string    `gorm:"size:64;not null;index" json:"tenant_id"`
	NotifyType string    `gorm:"size:32;not null" json:"notify_type"`
	Target     string    `gorm:"size:256;not null" json:"target"`
	Events     string    `gorm:"size:512" json:"events"`
	Enabled    bool      `gorm:"default:true" json:"enabled"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type CreateNotificationRequest struct {
	TenantID   string `json:"tenant_id" binding:"required"`
	NotifyType string `json:"notify_type" binding:"required"`
	Target     string `json:"target" binding:"required"`
	Events     string `json:"events"`
}
