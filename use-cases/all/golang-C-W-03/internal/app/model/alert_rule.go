package model

import "time"

const (
	AlertSeverityLow    = "low"
	AlertSeverityMedium = "medium"
	AlertSeverityHigh   = "high"
)

var AllowedAlertSeverities = map[string]bool{
	"low": true, "medium": true, "high": true,
}

var AllowedAlertTypes = map[string]bool{
	"threshold": true, "pattern": true, "anomaly": true,
}

type AlertRule struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	TenantID  string    `gorm:"size:64;not null;index" json:"tenant_id"`
	Name      string    `gorm:"size:128;not null" json:"name"`
	AlertType string    `gorm:"size:32;not null" json:"alert_type"`
	Severity  string    `gorm:"size:16;default:medium" json:"severity"`
	Pattern   string    `gorm:"size:512" json:"pattern"`
	Threshold int       `gorm:"default:0" json:"threshold"`
	Enabled   bool      `gorm:"default:true" json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateAlertRuleRequest struct {
	TenantID  string `json:"tenant_id" binding:"required"`
	Name      string `json:"name" binding:"required"`
	AlertType string `json:"alert_type" binding:"required"`
	Severity  string `json:"severity"`
	Pattern   string `json:"pattern"`
	Threshold int    `json:"threshold"`
}
