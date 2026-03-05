package model

import "time"

const (
	ChannelTypeEmail  = "email"
	ChannelTypeSMS    = "sms"
	ChannelTypeSlack  = "slack"
	ChannelTypeWebhook = "webhook"

	ChannelStatusActive   = "active"
	ChannelStatusInactive = "inactive"
)

var AllowedChannelTypes = map[string]bool{
	ChannelTypeEmail:   true,
	ChannelTypeSMS:     true,
	ChannelTypeSlack:   true,
	ChannelTypeWebhook: true,
}

var NotificationChannelPriority = map[string]int{
	ChannelTypeWebhook: 1,
	ChannelTypeSlack:   2,
	ChannelTypeEmail:   3,
	ChannelTypeSMS:     4,
}

type NotificationChannel struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	TenantID    string    `gorm:"size:64;not null;index" json:"tenant_id"`
	Name        string    `gorm:"size:128;not null" json:"name"`
	ChannelType string    `gorm:"size:32;not null" json:"channel_type"`
	Config      string    `gorm:"type:text" json:"config"`
	Status      string    `gorm:"size:32;default:active" json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateChannelRequest struct {
	TenantID    string `json:"tenant_id" binding:"required"`
	Name        string `json:"name" binding:"required"`
	ChannelType string `json:"channel_type" binding:"required"`
	Config      string `json:"config"`
}
