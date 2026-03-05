package model

import "time"

const (
	CategoryStatusActive   = "active"
	CategoryStatusInactive = "inactive"
)

var AllowedContentActions = map[string]bool{
	"download": true,
	"preview":  true,
	"publish":  true,
}

type Category struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	TenantID    string    `gorm:"size:64;not null;index" json:"tenant_id"`
	Name        string    `gorm:"size:128;not null" json:"name"`
	Code        string    `gorm:"size:64;not null;uniqueIndex" json:"code"`
	Description string    `gorm:"size:512" json:"description"`
	Status      string    `gorm:"size:32;default:active" json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ContentActionRequest struct {
	TenantID   string `json:"tenant_id" binding:"required"`
	Action     string `json:"action" binding:"required"`
	TemplateID uint   `json:"template_id" binding:"required"`
	UserID     string `json:"user_id"`
}
