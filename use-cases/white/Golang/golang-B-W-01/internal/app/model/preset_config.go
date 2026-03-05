package model

import "time"

const (
	PresetConfigStatusActive   = "active"
	PresetConfigStatusInactive = "inactive"

	MaxPresetDurationSeconds = 14400
	MaxPresetFileSizeBytes   = 10737418240
)

var AllowedPresetNames = map[string]bool{
	"hd_standard":   true,
	"hd_high":       true,
	"sd_standard":   true,
	"sd_low":        true,
	"audio_only":    true,
	"web_optimized": true,
	"mobile_low":    true,
	"mobile_high":   true,
}

type PresetConfig struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	Name        string    `gorm:"size:64;not null;uniqueIndex" json:"name"`
	TenantID    string    `gorm:"size:64;not null;index" json:"tenant_id"`
	VideoCodec  string    `gorm:"size:32" json:"video_codec"`
	AudioCodec  string    `gorm:"size:32" json:"audio_codec"`
	Resolution  string    `gorm:"size:16" json:"resolution"`
	Bitrate     string    `gorm:"size:16" json:"bitrate"`
	Status      string    `gorm:"size:32;default:active" json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type PresetProfile struct {
	PresetConfig
	Description string `json:"description"`
	MaxDuration int    `json:"max_duration"`
	MaxFileSize int64  `json:"max_file_size"`
}

type CreatePresetRequest struct {
	Name       string `json:"name" binding:"required"`
	TenantID   string `json:"tenant_id" binding:"required"`
	VideoCodec string `json:"video_codec"`
	AudioCodec string `json:"audio_codec"`
	Resolution string `json:"resolution"`
	Bitrate    string `json:"bitrate"`
}

type UpdatePresetRequest struct {
	VideoCodec string `json:"video_codec"`
	AudioCodec string `json:"audio_codec"`
	Resolution string `json:"resolution"`
	Bitrate    string `json:"bitrate"`
	Status     string `json:"status"`
}

type PresetResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}
