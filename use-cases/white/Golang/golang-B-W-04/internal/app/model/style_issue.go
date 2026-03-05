package model

import "time"

const (
	StyleIssueSeverityError   = "error"
	StyleIssueSeverityWarning = "warning"
	StyleIssueSeverityInfo    = "info"
)

var AllowedStyleRuleCategories = map[string]bool{
	"naming":       true,
	"formatting":   true,
	"imports":      true,
	"complexity":   true,
	"documentation": true,
}

type StyleIssue struct {
	ID         uint      `gorm:"primarykey" json:"id"`
	TaskID     uint      `gorm:"not null;index" json:"task_id"`
	TenantID   string    `gorm:"size:64;not null;index" json:"tenant_id"`
	FilePath   string    `gorm:"size:512" json:"file_path"`
	Line       int       `json:"line"`
	Column     int       `json:"column"`
	Severity   string    `gorm:"size:32" json:"severity"`
	RuleID     string    `gorm:"size:64" json:"rule_id"`
	Category   string    `gorm:"size:32" json:"category"`
	Message    string    `gorm:"size:1024" json:"message"`
	Suggestion string    `gorm:"size:1024" json:"suggestion,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

type CreateStyleCheckRequest struct {
	TenantID    string `json:"tenant_id" binding:"required"`
	ProjectName string `json:"project_name" binding:"required"`
	Language    string `json:"language" binding:"required"`
	SourceDir   string `json:"source_dir" binding:"required"`
	ConfigFile  string `json:"config_file"`
	Category    string `json:"category"`
}

type StyleCheckResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}
