package model

import "time"

const (
	TaskStatusPending   = "pending"
	TaskStatusRunning   = "running"
	TaskStatusDone      = "done"
	TaskStatusFailed    = "failed"
	TaskStatusCancelled = "cancelled"

	MaxDurationSeconds = 7200
	DefaultTimeout     = 3600
)

var AllowedVideoCodecs = map[string]bool{
	"libx264":  true,
	"libx265":  true,
	"libvpx":   true,
	"libvpx-vp9": true,
}

var AllowedAudioCodecs = map[string]bool{
	"aac":       true,
	"libmp3lame": true,
	"libvorbis": true,
	"libopus":   true,
}

var AllowedOutputFormats = map[string]bool{
	"mp4":  true,
	"webm": true,
	"avi":  true,
	"mov":  true,
	"mp3":  true,
	"aac":  true,
	"ogg":  true,
	"flac": true,
	"wav":  true,
}

var AllowedResolutions = map[string]bool{
	"360p":  true,
	"480p":  true,
	"720p":  true,
	"1080p": true,
	"2160p": true,
}

var ResolutionMap = map[string]string{
	"360p":  "640x360",
	"480p":  "854x480",
	"720p":  "1280x720",
	"1080p": "1920x1080",
	"2160p": "3840x2160",
}

var AllowedPresets = map[string]bool{
	"ultrafast": true,
	"superfast": true,
	"veryfast":  true,
	"faster":    true,
	"fast":      true,
	"medium":    true,
	"slow":      true,
	"slower":    true,
	"veryslow":  true,
}

type TranscodeTask struct {
	ID           uint      `gorm:"primarykey" json:"id"`
	TenantID     string    `gorm:"size:64;not null;index" json:"tenant_id"`
	InputPath    string    `gorm:"size:512;not null" json:"input_path"`
	OutputPath   string    `gorm:"size:512" json:"output_path"`
	OutputFormat string    `gorm:"size:16;not null" json:"output_format"`
	VideoCodec   string    `gorm:"size:32" json:"video_codec"`
	AudioCodec   string    `gorm:"size:32" json:"audio_codec"`
	Resolution   string    `gorm:"size:16" json:"resolution"`
	Preset       string    `gorm:"size:16;default:medium" json:"preset"`
	VideoBitrate string    `gorm:"size:16" json:"video_bitrate"`
	AudioBitrate string    `gorm:"size:16" json:"audio_bitrate"`
	Status       string    `gorm:"size:32;default:pending" json:"status"`
	Progress     int       `gorm:"default:0" json:"progress"`
	ErrorMsg     string    `gorm:"size:512" json:"error_msg,omitempty"`
	StartedAt    *time.Time `json:"started_at"`
	FinishedAt   *time.Time `json:"finished_at"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CreateTaskRequest struct {
	TenantID     string `json:"tenant_id" binding:"required"`
	InputPath    string `json:"input_path" binding:"required"`
	OutputFormat string `json:"output_format" binding:"required"`
	VideoCodec   string `json:"video_codec"`
	AudioCodec   string `json:"audio_codec"`
	Resolution   string `json:"resolution"`
	Preset       string `json:"preset"`
	VideoBitrate string `json:"video_bitrate"`
	AudioBitrate string `json:"audio_bitrate"`
}

type TranscodeResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}
