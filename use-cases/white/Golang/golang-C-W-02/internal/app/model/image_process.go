package model

import "time"

const (
	ImageProcessStatusPending  = "pending"
	ImageProcessStatusDone     = "done"
	ImageProcessStatusFailed   = "failed"
)

var TransformPresets = map[string][2]int{
	"thumbnail_sm": {128, 128},
	"thumbnail_md": {256, 256},
	"thumbnail_lg": {512, 512},
	"preview":      {800, 600},
	"full":         {1920, 1080},
}

type ImageProcessTask struct {
	ID         uint      `gorm:"primarykey" json:"id"`
	TenantID   string    `gorm:"size:64;not null;index" json:"tenant_id"`
	FileID     uint      `gorm:"not null;index" json:"file_id"`
	Preset     string    `gorm:"size:32;default:thumbnail_md" json:"preset"`
	OutputPath string    `gorm:"size:512" json:"output_path,omitempty"`
	Status     string    `gorm:"size:32;default:pending" json:"status"`
	ErrorMsg   string    `gorm:"size:512" json:"error_msg,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
