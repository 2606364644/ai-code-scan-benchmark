package model

import "time"

const (
	EventLogStatusPending   = "pending"
	EventLogStatusDelivered = "delivered"
	EventLogStatusFailed    = "failed"
	EventLogStatusSkipped   = "skipped"

	MaxPayloadSizeBytes = 64 * 1024
)

type EventLog struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	TenantID    string    `gorm:"size:64;not null;index" json:"tenant_id"`
	EventType   string    `gorm:"size:128;not null;index" json:"event_type"`
	Payload     string    `gorm:"type:text" json:"payload"`
	Status      string    `gorm:"size:32;default:pending" json:"status"`
	ChannelType string    `gorm:"size:32" json:"channel_type"`
	FailReason  string    `gorm:"size:512" json:"fail_reason,omitempty"`
	ProcessedAt *time.Time `json:"processed_at"`
	CreatedAt   time.Time `json:"created_at"`
}

type EventSubscription struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	TenantID    string    `gorm:"size:64;not null;index" json:"tenant_id"`
	EventType   string    `gorm:"size:128;not null" json:"event_type"`
	ChannelID   uint      `gorm:"not null" json:"channel_id"`
	Status      string    `gorm:"size:32;default:active" json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type TriggerDispatchRequest struct {
	TenantID  string                 `json:"tenant_id" binding:"required"`
	EventType string                 `json:"event_type" binding:"required"`
	Payload   map[string]interface{} `json:"payload" binding:"required"`
}
