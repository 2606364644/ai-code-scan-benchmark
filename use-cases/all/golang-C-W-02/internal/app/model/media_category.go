package model

import "time"

const (
	MediaCategoryStatusActive   = "active"
	MediaCategoryStatusInactive = "inactive"
)

var AllowedMediaTypes = map[string]bool{
	"image":    true,
	"video":    true,
	"document": true,
	"audio":    true,
}

type MediaCategory struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	TenantID    string    `gorm:"size:64;not null;index" json:"tenant_id"`
	Name        string    `gorm:"size:128;not null" json:"name"`
	MediaType   string    `gorm:"size:32;not null" json:"media_type"`
	Description string    `gorm:"size:512" json:"description"`
	Status      string    `gorm:"size:32;default:active" json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
