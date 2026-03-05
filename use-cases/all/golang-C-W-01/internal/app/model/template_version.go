package model

import "time"

const (
	VersionStatusActive   = "active"
	VersionStatusArchived = "archived"
)

type TemplateVersion struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	TemplateID  uint      `gorm:"not null;index" json:"template_id"`
	TenantID    string    `gorm:"size:64;not null;index" json:"tenant_id"`
	VersionNum  int       `gorm:"not null" json:"version_num"`
	FileName    string    `gorm:"size:256;not null" json:"file_name"`
	FilePath    string    `gorm:"size:512;not null" json:"file_path"`
	SizeBytes   int64     `gorm:"default:0" json:"size_bytes"`
	ChangeNotes string    `gorm:"size:1024" json:"change_notes"`
	CreatedBy   string    `gorm:"size:64" json:"created_by"`
	Status      string    `gorm:"size:32;default:active" json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type CreateVersionRequest struct {
	TenantID    string `json:"tenant_id" binding:"required"`
	TemplateID  uint   `json:"template_id" binding:"required"`
	ChangeNotes string `json:"change_notes"`
	CreatedBy   string `json:"created_by"`
}
