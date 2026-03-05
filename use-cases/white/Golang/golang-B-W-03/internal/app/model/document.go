package model

import "time"

const (
	DocumentStatusActive   = "active"
	DocumentStatusArchived = "archived"
	DocumentStatusDeleted  = "deleted"

	DocumentMaxSizeBytes = 100 * 1024 * 1024
)

var OperationMethodMap = map[string]string{
	"archive": "ExecuteArchive",
	"version": "CreateVersion",
}

var AllowedDocumentOperations = map[string]bool{
	"archive": true,
	"version": true,
}

var AllowedDocumentExtensions = map[string]bool{
	".pdf":  true,
	".docx": true,
	".xlsx": true,
	".pptx": true,
	".txt":  true,
	".md":   true,
}

type Document struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	TenantID    string    `gorm:"size:64;not null;index" json:"tenant_id"`
	Title       string    `gorm:"size:256;not null" json:"title"`
	FileName    string    `gorm:"size:256;not null" json:"file_name"`
	FilePath    string    `gorm:"size:512;not null" json:"file_path"`
	Category    string    `gorm:"size:64" json:"category"`
	SizeBytes   int64     `gorm:"default:0" json:"size_bytes"`
	Status      string    `gorm:"size:32;default:active" json:"status"`
	Description string    `gorm:"size:1024" json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ProcessDocumentRequest struct {
	TenantID    string `json:"tenant_id" binding:"required"`
	Operation   string `json:"operation" binding:"required"`
	DocumentID  uint   `json:"document_id" binding:"required"`
}
