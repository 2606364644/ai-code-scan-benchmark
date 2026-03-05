package model

import "time"

const (
	ScanTypeStatic  = "static"
	ScanTypeDynamic = "dynamic"
	ScanTypeSCA     = "sca"
)

var AllowedScanTypes = map[string]bool{
	"static":  true,
	"dynamic": true,
	"sca":     true,
}

var AllowedRulesets = map[string]bool{
	"default": true,
	"strict":  true,
	"minimal": true,
	"custom":  true,
}

type ScanConfig struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	TenantID  string    `gorm:"size:64;not null;index" json:"tenant_id"`
	Name      string    `gorm:"size:128;not null" json:"name"`
	ScanType  string    `gorm:"size:32;not null" json:"scan_type"`
	Ruleset   string    `gorm:"size:32;default:default" json:"ruleset"`
	Enabled   bool      `gorm:"default:true" json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateScanConfigRequest struct {
	TenantID string `json:"tenant_id" binding:"required"`
	Name     string `json:"name" binding:"required"`
	ScanType string `json:"scan_type" binding:"required"`
	Ruleset  string `json:"ruleset"`
}
