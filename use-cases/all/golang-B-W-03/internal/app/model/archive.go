package model

import "time"

const (
	ArchiveStatusPending    = "pending"
	ArchiveStatusProcessing = "processing"
	ArchiveStatusReady      = "ready"
	ArchiveStatusFailed     = "failed"
	ArchiveStatusExpired    = "expired"

	MaxFilesPerArchive  = 500
	MaxArchiveSizeBytes = 500 * 1024 * 1024
	MaxFileNameLength   = 255
	ArchiveTTLSeconds   = 3600
)

var AllowedArchiveFormats = map[string]bool{
	"zip":     true,
	"tar.gz":  true,
	"tar.bz2": true,
}

var AllowedFileNameChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_."

type ArchiveJob struct {
	ID           uint      `gorm:"primarykey" json:"id"`
	TenantID     string    `gorm:"size:64;not null;index" json:"tenant_id"`
	Name         string    `gorm:"size:128;not null" json:"name"`
	Format       string    `gorm:"size:16;default:zip" json:"format"`
	SourceDir    string    `gorm:"size:512;not null" json:"source_dir"`
	OutputPath   string    `gorm:"size:512" json:"output_path,omitempty"`
	FileCount    int       `gorm:"default:0" json:"file_count"`
	TotalSize    int64     `gorm:"default:0" json:"total_size"`
	Status       string    `gorm:"size:32;default:pending" json:"status"`
	ErrorMsg     string    `gorm:"size:512" json:"error_msg,omitempty"`
	ExpiresAt    *time.Time `json:"expires_at"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type ArchiveFile struct {
	ID        uint   `gorm:"primarykey" json:"id"`
	JobID     uint   `gorm:"not null;index" json:"job_id"`
	FileName  string `gorm:"size:255;not null" json:"file_name"`
	FilePath  string `gorm:"size:512;not null" json:"file_path"`
	SizeBytes int64  `gorm:"default:0" json:"size_bytes"`
}

type CreateArchiveRequest struct {
	TenantID  string   `json:"tenant_id" binding:"required"`
	Name      string   `json:"name" binding:"required"`
	Format    string   `json:"format"`
	SourceDir string   `json:"source_dir" binding:"required"`
	FileNames []string `json:"file_names" binding:"required"`
}

type ArchiveResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}
