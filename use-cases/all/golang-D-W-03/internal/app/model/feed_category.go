package model

import "time"

var AllowedFeedCategories = map[string]bool{
	"tech": true, "news": true, "blog": true, "podcast": true, "video": true,
}

type FeedCategory struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	TenantID    string    `gorm:"size:64;not null;index" json:"tenant_id"`
	Name        string    `gorm:"size:64;not null" json:"name"`
	Category    string    `gorm:"size:32;default:blog" json:"category"`
	Description string    `gorm:"size:256" json:"description"`
	Enabled     bool      `gorm:"default:true" json:"enabled"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateFeedCategoryRequest struct {
	TenantID    string `json:"tenant_id" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Category    string `json:"category" binding:"required"`
	Description string `json:"description"`
}
