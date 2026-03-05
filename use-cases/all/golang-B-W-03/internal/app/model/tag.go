package model

import "time"

const (
	TagMaxLength = 32
	TagMaxCount  = 20
)

var AllowedTagColors = map[string]bool{
	"red": true, "blue": true, "green": true, "yellow": true, "purple": true, "gray": true,
}

type DocumentTag struct {
	ID         uint      `gorm:"primarykey" json:"id"`
	TenantID   string    `gorm:"size:64;not null;index" json:"tenant_id"`
	DocumentID uint      `gorm:"not null;index" json:"document_id"`
	Name       string    `gorm:"size:32;not null" json:"name"`
	Color      string    `gorm:"size:16;default:gray" json:"color"`
	CreatedAt  time.Time `json:"created_at"`
}

type AddTagRequest struct {
	TenantID   string `json:"tenant_id" binding:"required"`
	DocumentID uint   `json:"document_id" binding:"required"`
	Name       string `json:"name" binding:"required"`
	Color      string `json:"color"`
}
