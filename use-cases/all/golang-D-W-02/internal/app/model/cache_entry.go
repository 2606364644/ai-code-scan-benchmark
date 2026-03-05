package model

import "time"

const (
	CacheStatusHit     = "hit"
	CacheStatusMiss    = "miss"
	CacheStatusExpired = "expired"
	CacheStatusEvicted = "evicted"
)

var AllowedCDNRequestTypes = map[string]bool{
	"fetch":     true,
	"refresh":   true,
	"thumbnail": true,
}

var CDNTransformPresets = map[string][2]int{
	"thumb_sm":  {128, 128},
	"thumb_md":  {256, 256},
	"thumb_lg":  {512, 512},
	"preview":   {800, 600},
	"full_hd":   {1920, 1080},
}

type CacheEntry struct {
	ID           uint      `gorm:"primarykey" json:"id"`
	TenantID     string    `gorm:"size:64;not null;index" json:"tenant_id"`
	CacheKey     string    `gorm:"size:512;not null;uniqueIndex" json:"cache_key"`
	SourceURL    string    `gorm:"size:1024;not null" json:"source_url"`
	ContentType  string    `gorm:"size:64" json:"content_type"`
	FileSizeBytes int64    `gorm:"default:0" json:"file_size_bytes"`
	HitCount     int       `gorm:"default:0" json:"hit_count"`
	Status       string    `gorm:"size:32;default:miss" json:"status"`
	ExpiresAt    *time.Time `json:"expires_at"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CDNRequestPayload struct {
	TenantID     string `json:"tenant_id" binding:"required"`
	RequestType  string `json:"request_type" binding:"required"`
	ProxyID      uint   `json:"proxy_id" binding:"required"`
	SourceURL    string `json:"source_url"`
	OutputFormat string `json:"output_format"`
	Quality      int    `json:"quality"`
}
