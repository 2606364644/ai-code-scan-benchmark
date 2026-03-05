package model

import "time"

const (
	MediaJobStatusQueued    = "queued"
	MediaJobStatusRunning   = "running"
	MediaJobStatusCompleted = "completed"
	MediaJobStatusFailed    = "failed"
)

var AllowedTaskTypes = map[string]bool{
	"transcode": true,
	"thumbnail": true,
	"batch":     true,
}

type MediaJob struct {
	ID         uint       `gorm:"primarykey" json:"id"`
	TenantID   string     `gorm:"size:64;not null;index" json:"tenant_id"`
	TaskType   string     `gorm:"size:32;not null" json:"task_type"`
	RefID      uint       `gorm:"not null" json:"ref_id"`
	Priority   int        `gorm:"default:5" json:"priority"`
	Status     string     `gorm:"size:32;default:queued" json:"status"`
	RetryCount int        `gorm:"default:0" json:"retry_count"`
	ErrorMsg   string     `gorm:"size:512" json:"error_msg,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type DispatchRequest struct {
	TenantID string `json:"tenant_id" binding:"required"`
	TaskType string `json:"task_type" binding:"required"`
	RefID    uint   `json:"ref_id" binding:"required"`
	Priority int    `json:"priority"`
}
