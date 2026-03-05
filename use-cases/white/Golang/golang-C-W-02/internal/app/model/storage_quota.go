package model

import "time"

const (
	DefaultQuotaBytes  int64 = 5 * 1024 * 1024 * 1024
	MaxSingleFileBytes int64 = 500 * 1024 * 1024
)

type StorageQuota struct {
	ID         uint      `gorm:"primarykey" json:"id"`
	TenantID   string    `gorm:"size:64;not null;uniqueIndex" json:"tenant_id"`
	UsedBytes  int64     `gorm:"default:0" json:"used_bytes"`
	QuotaBytes int64     `gorm:"default:5368709120" json:"quota_bytes"`
	UpdatedAt  time.Time `json:"updated_at"`
}
