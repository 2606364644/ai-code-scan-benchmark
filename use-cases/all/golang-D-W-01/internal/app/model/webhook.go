package model

import (
	"time"
)

const (
	WebhookStatusActive   = "active"
	WebhookStatusInactive = "inactive"
	WebhookStatusFailed   = "failed"

	DeliveryStatusPending = "pending"
	DeliveryStatusSuccess = "success"
	DeliveryStatusFailed  = "failed"

	MaxRetryCount      = 5
	MaxTimeoutSeconds  = 30
	DefaultRetryCount  = 3
	DefaultTimeout     = 10
)

var AllowedEventTypes = map[string]bool{
	"order.created":   true,
	"order.paid":      true,
	"order.cancelled": true,
	"refund.created":  true,
	"refund.approved": true,
	"user.registered": true,
	"user.updated":    true,
}

var AllowedWebhookDomains = map[string]bool{
	"api.partner-a.com":    true,
	"hooks.partner-b.com":  true,
	"notify.partner-c.net": true,
	"callback.partner-d.io": true,
	"webhook.partner-e.com": true,
}

type WebhookConfig struct {
	ID             uint      `gorm:"primarykey" json:"id"`
	TenantID       string    `gorm:"size:64;not null;index" json:"tenant_id"`
	Name           string    `gorm:"size:128;not null" json:"name"`
	TargetURL      string    `gorm:"size:512;not null" json:"target_url"`
	EventTypes     string    `gorm:"size:512;not null" json:"event_types"`
	SecretToken    string    `gorm:"size:256;not null" json:"-"`
	Status         string    `gorm:"size:32;default:active" json:"status"`
	RetryCount     int       `gorm:"default:3" json:"retry_count"`
	TimeoutSeconds int       `gorm:"default:10" json:"timeout_seconds"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type WebhookDelivery struct {
	ID           uint      `gorm:"primarykey" json:"id"`
	WebhookID    uint      `gorm:"not null;index" json:"webhook_id"`
	TenantID     string    `gorm:"size:64;not null;index" json:"tenant_id"`
	EventType    string    `gorm:"size:128;not null" json:"event_type"`
	Payload      string    `gorm:"type:text" json:"payload"`
	Status       string    `gorm:"size:32;default:pending" json:"status"`
	StatusCode   int       `gorm:"default:0" json:"status_code"`
	ResponseBody string    `gorm:"type:text" json:"response_body"`
	FailReason   string    `gorm:"size:512" json:"fail_reason"`
	AttemptCount int       `gorm:"default:0" json:"attempt_count"`
	DeliveredAt  *time.Time `json:"delivered_at"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CreateWebhookRequest struct {
	TenantID       string   `json:"tenant_id" binding:"required"`
	Name           string   `json:"name" binding:"required"`
	TargetURL      string   `json:"target_url" binding:"required"`
	EventTypes     []string `json:"event_types" binding:"required"`
	SecretToken    string   `json:"secret_token"`
	RetryCount     int      `json:"retry_count"`
	TimeoutSeconds int      `json:"timeout_seconds"`
}

type UpdateWebhookRequest struct {
	Name           string   `json:"name"`
	TargetURL      string   `json:"target_url"`
	EventTypes     []string `json:"event_types"`
	SecretToken    string   `json:"secret_token"`
	RetryCount     int      `json:"retry_count"`
	TimeoutSeconds int      `json:"timeout_seconds"`
}

type TriggerEventRequest struct {
	TenantID  string                 `json:"tenant_id" binding:"required"`
	EventType string                 `json:"event_type" binding:"required"`
	Payload   map[string]interface{} `json:"payload" binding:"required"`
}

type WebhookResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}
