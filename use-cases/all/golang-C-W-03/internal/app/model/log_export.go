package model

import "time"

const (
	ExportStatusPending    = "pending"
	ExportStatusProcessing = "processing"
	ExportStatusReady      = "ready"
	ExportStatusFailed     = "failed"

	MaxLogFileSizeBytes = 100 * 1024 * 1024
	ExportTTLSeconds    = 1800
)

var AllowedLogDirs = []string{
	"/var/log/app",
	"/var/log/nginx",
	"/var/log/audit",
}

var AllowedLogExtensions = map[string]bool{
	".log": true,
	".txt": true,
	".gz":  true,
}

type LogExportJob struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	TenantID    string    `gorm:"size:64;not null;index" json:"tenant_id"`
	OperatorID  string    `gorm:"size:64" json:"operator_id"`
	LogFileName string    `gorm:"size:256;not null" json:"log_file_name"`
	LogDir      string    `gorm:"size:512;not null" json:"log_dir"`
	OutputPath  string    `gorm:"size:512" json:"output_path,omitempty"`
	Status      string    `gorm:"size:32;default:pending" json:"status"`
	FileSizeBytes int64   `gorm:"default:0" json:"file_size_bytes"`
	ErrorMsg    string    `gorm:"size:512" json:"error_msg,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type LogFileInfo struct {
	ID         uint      `gorm:"primarykey" json:"id"`
	TenantID   string    `gorm:"size:64;not null;index" json:"tenant_id"`
	FileName   string    `gorm:"size:256;not null" json:"file_name"`
	LogDir     string    `gorm:"size:512;not null" json:"log_dir"`
	SizeBytes  int64     `gorm:"default:0" json:"size_bytes"`
	ModifiedAt time.Time `json:"modified_at"`
	IndexedAt  time.Time `json:"indexed_at"`
}

type CreateExportRequest struct {
	TenantID    string `json:"tenant_id" binding:"required"`
	OperatorID  string `json:"operator_id"`
	LogFileName string `json:"log_file_name" binding:"required"`
	LogDir      string `json:"log_dir" binding:"required"`
}

type LogExportResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}
