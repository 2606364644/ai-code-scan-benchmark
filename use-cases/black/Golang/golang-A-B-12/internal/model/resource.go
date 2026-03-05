package model

import "time"

type ResourceType string

const (
	ResourceTypeFile    ResourceType = "file"
	ResourceTypeDB      ResourceType = "database"
	ResourceTypeService ResourceType = "service"
)

type TenantResource struct {
	ID         int64        `json:"id"`
	TenantID   int64        `json:"tenant_id"`
	Name       string       `json:"name"`
	Type       ResourceType `json:"type"`
	Config     string       `json:"config"`
	IsEnabled  bool         `json:"is_enabled"`
	CreatedAt  time.Time    `json:"created_at"`
}
