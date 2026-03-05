package model

import "time"

type WebhookConfig struct {
	ID          string            `json:"id"`
	Name        string            `json:"name" binding:"required"`
	TargetURL   string            `json:"target_url" binding:"required"`
	Events      []string          `json:"events" binding:"required"`
	Secret      string            `json:"secret"`
	Headers     map[string]string `json:"headers"`
	Active      bool              `json:"active"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

type WebhookEvent struct {
	ID         string                 `json:"id"`
	WebhookID  string                 `json:"webhook_id"`
	EventType  string                 `json:"event_type"`
	Payload    map[string]interface{} `json:"payload"`
	OccurredAt time.Time              `json:"occurred_at"`
}

type WebhookRegisterRequest struct {
	Name      string            `json:"name" binding:"required"`
	TargetURL string            `json:"target_url" binding:"required"`
	Events    []string          `json:"events" binding:"required"`
	Secret    string            `json:"secret"`
	Headers   map[string]string `json:"headers"`
}

type WebhookRegisterResponse struct {
	Success   bool   `json:"success"`
	WebhookID string `json:"webhook_id"`
	Message   string `json:"message"`
}

type WebhookListResponse struct {
	Success  bool            `json:"success"`
	Total    int             `json:"total"`
	Webhooks []WebhookConfig `json:"webhooks"`
}
