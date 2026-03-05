package model

import "time"

const (
	PublishStatusPending   = "pending"
	PublishStatusPublished = "published"
	PublishStatusRevoked   = "revoked"
)

type PublishRecord struct {
	ID         uint      `gorm:"primarykey" json:"id"`
	TenantID   string    `gorm:"size:64;not null;index" json:"tenant_id"`
	TemplateID uint      `gorm:"not null;index" json:"template_id"`
	PublishedBy string   `gorm:"size:64" json:"published_by"`
	Version    string    `gorm:"size:32" json:"version"`
	Status     string    `gorm:"size:32;default:pending" json:"status"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
