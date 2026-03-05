package model

import "time"

const (
	ThumbnailStatusPending   = "pending"
	ThumbnailStatusReady     = "ready"
	ThumbnailStatusFailed    = "failed"

	DefaultThumbnailPreset = "medium"
)

var ThumbnailPresets = map[string][2]int{
	"small":  {160, 90},
	"medium": {320, 180},
	"large":  {640, 360},
	"hd":     {1280, 720},
}

type ThumbnailTask struct {
	ID         uint       `gorm:"primarykey" json:"id"`
	TenantID   string     `gorm:"size:64;not null;index" json:"tenant_id"`
	SourcePath string     `gorm:"size:512;not null" json:"source_path"`
	OutputPath string     `gorm:"size:512" json:"output_path,omitempty"`
	Preset     string     `gorm:"size:32;default:medium" json:"preset"`
	TimeOffset int        `gorm:"default:0" json:"time_offset"`
	Status     string     `gorm:"size:32;default:pending" json:"status"`
	ErrorMsg   string     `gorm:"size:512" json:"error_msg,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type CreateThumbnailRequest struct {
	TenantID   string `json:"tenant_id" binding:"required"`
	SourcePath string `json:"source_path" binding:"required"`
	Preset     string `json:"preset"`
	TimeOffset int    `json:"time_offset"`
}
