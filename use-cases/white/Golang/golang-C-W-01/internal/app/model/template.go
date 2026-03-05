package model

import "time"

const (
	TemplateStatusActive   = "active"
	TemplateStatusInactive = "inactive"
	TemplateStatusDraft    = "draft"

	TemplateRootDir = "/var/app/templates"
	MaxTemplateSize = 5 * 1024 * 1024
)

var AllowedTemplateCategories = map[string]bool{
	"email":    true,
	"invoice":  true,
	"report":   true,
	"contract": true,
	"notice":   true,
}

var AllowedTemplateExtensions = map[string]bool{
	".html": true,
	".txt":  true,
	".md":   true,
	".pdf":  true,
}

type Template struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	TenantID    string    `gorm:"size:64;not null;index" json:"tenant_id"`
	Name        string    `gorm:"size:128;not null" json:"name"`
	Category    string    `gorm:"size:32;not null" json:"category"`
	FileName    string    `gorm:"size:256;not null" json:"file_name"`
	Description string    `gorm:"size:512" json:"description"`
	Version     string    `gorm:"size:32;default:1.0" json:"version"`
	Status      string    `gorm:"size:32;default:active" json:"status"`
	SizeBytes   int64     `gorm:"default:0" json:"size_bytes"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type TemplateDownloadRecord struct {
	ID         uint      `gorm:"primarykey" json:"id"`
	TemplateID uint      `gorm:"not null;index" json:"template_id"`
	TenantID   string    `gorm:"size:64;not null;index" json:"tenant_id"`
	UserID     string    `gorm:"size:64" json:"user_id"`
	IPAddress  string    `gorm:"size:64" json:"ip_address"`
	DownloadAt time.Time `json:"download_at"`
}

type CreateTemplateRequest struct {
	TenantID    string `json:"tenant_id" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Category    string `json:"category" binding:"required"`
	FileName    string `json:"file_name" binding:"required"`
	Description string `json:"description"`
	Version     string `json:"version"`
}

type UpdateTemplateRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Version     string `json:"version"`
	Status      string `json:"status"`
}

type DownloadRequest struct {
	TemplateID uint   `json:"template_id" binding:"required"`
	TenantID   string `json:"tenant_id" binding:"required"`
	UserID     string `json:"user_id"`
}

type TemplateResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}
