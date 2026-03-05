package model

import "time"

const (
	ProxyStatusPending  = "pending"
	ProxyStatusCached   = "cached"
	ProxyStatusFailed   = "failed"

	MaxImageSizeBytes = 10 * 1024 * 1024
	MaxCacheDuration  = 7 * 24 * 3600

	DefaultCacheSeconds = 3600
	DefaultQuality      = 85
)

var AllowedImageFormats = map[string]bool{
	"jpeg": true,
	"jpg":  true,
	"png":  true,
	"gif":  true,
	"webp": true,
}

var AllowedOutputFormats = map[string]bool{
	"jpeg": true,
	"png":  true,
	"webp": true,
}

var BlockedIPRanges = []string{
	"10.0.0.0/8",
	"172.16.0.0/12",
	"192.168.0.0/16",
	"127.0.0.0/8",
	"169.254.0.0/16",
	"::1/128",
	"fc00::/7",
}

type ImageProxyConfig struct {
	ID             uint      `gorm:"primarykey" json:"id"`
	TenantID       string    `gorm:"size:64;not null;index" json:"tenant_id"`
	Name           string    `gorm:"size:128;not null" json:"name"`
	SourceURL      string    `gorm:"size:1024;not null" json:"source_url"`
	OutputFormat   string    `gorm:"size:16;default:jpeg" json:"output_format"`
	Quality        int       `gorm:"default:85" json:"quality"`
	MaxWidth       int       `gorm:"default:0" json:"max_width"`
	MaxHeight      int       `gorm:"default:0" json:"max_height"`
	CacheSeconds   int       `gorm:"default:3600" json:"cache_seconds"`
	Status         string    `gorm:"size:32;default:pending" json:"status"`
	CachedPath     string    `gorm:"size:512" json:"cached_path,omitempty"`
	ContentType    string    `gorm:"size:64" json:"content_type,omitempty"`
	FileSizeBytes  int64     `gorm:"default:0" json:"file_size_bytes"`
	FailReason     string    `gorm:"size:512" json:"fail_reason,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type FetchImageRequest struct {
	TenantID     string `json:"tenant_id" binding:"required"`
	Name         string `json:"name" binding:"required"`
	SourceURL    string `json:"source_url" binding:"required"`
	OutputFormat string `json:"output_format"`
	Quality      int    `json:"quality"`
	MaxWidth     int    `json:"max_width"`
	MaxHeight    int    `json:"max_height"`
	CacheSeconds int    `json:"cache_seconds"`
}

type UpdateProxyRequest struct {
	Name         string `json:"name"`
	Quality      int    `json:"quality"`
	MaxWidth     int    `json:"max_width"`
	MaxHeight    int    `json:"max_height"`
	CacheSeconds int    `json:"cache_seconds"`
}

type ProxyResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}
