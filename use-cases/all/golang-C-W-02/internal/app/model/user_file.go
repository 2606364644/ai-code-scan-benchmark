package model

import "time"

const (
	FileStatusActive  = "active"
	FileStatusDeleted = "deleted"

	UploadRootDir  = "/var/app/uploads"
	MaxUploadSize  = 50 * 1024 * 1024
	MaxPreviewSize = 10 * 1024 * 1024
)

var AllowedUploadExtensions = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".gif":  true,
	".webp": true,
	".pdf":  true,
	".doc":  true,
	".docx": true,
	".xls":  true,
	".xlsx": true,
	".txt":  true,
	".csv":  true,
}

var AllowedFileNameChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_."

type UserFile struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	TenantID    string    `gorm:"size:64;not null;index" json:"tenant_id"`
	UserID      string    `gorm:"size:64;not null;index" json:"user_id"`
	OriginalName string   `gorm:"size:256;not null" json:"original_name"`
	StoredName  string    `gorm:"size:256;not null" json:"stored_name"`
	StoredPath  string    `gorm:"size:512;not null" json:"stored_path"`
	FileSize    int64     `gorm:"not null" json:"file_size"`
	ContentType string    `gorm:"size:128" json:"content_type"`
	Status      string    `gorm:"size:32;default:active" json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type PreviewRequest struct {
	FileID   uint   `form:"file_id" binding:"required"`
	TenantID string `form:"tenant_id" binding:"required"`
	UserID   string `form:"user_id"`
}

type UploadResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}
