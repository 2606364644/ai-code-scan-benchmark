package model

import "time"

const (
	ReportStatusDraft     = "draft"
	ReportStatusGenerated = "generated"
	ReportStatusArchived  = "archived"

	ReportFormatHTML = "html"
	ReportFormatJSON = "json"
	ReportFormatPDF  = "pdf"
)

var AllowedReportFormats = map[string]bool{
	ReportFormatHTML: true,
	ReportFormatJSON: true,
	ReportFormatPDF:  true,
}

var AllowedPipelineSteps = map[string]bool{
	"code_analysis": true,
	"style_check":   true,
	"generate_report": true,
}

type QualityReport struct {
	ID           uint       `gorm:"primarykey" json:"id"`
	TenantID     string     `gorm:"size:64;not null;index" json:"tenant_id"`
	ProjectName  string     `gorm:"size:128;not null" json:"project_name"`
	TaskID       uint       `gorm:"not null;index" json:"task_id"`
	Format       string     `gorm:"size:16;default:json" json:"format"`
	ReportPath   string     `gorm:"size:512" json:"report_path,omitempty"`
	Status       string     `gorm:"size:32;default:draft" json:"status"`
	TotalIssues  int        `gorm:"default:0" json:"total_issues"`
	ErrorCount   int        `gorm:"default:0" json:"error_count"`
	WarningCount int        `gorm:"default:0" json:"warning_count"`
	InfoCount    int        `gorm:"default:0" json:"info_count"`
	Score        float64    `gorm:"default:0" json:"score"`
	GeneratedAt  *time.Time `json:"generated_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type CreateReportRequest struct {
	TenantID    string `json:"tenant_id" binding:"required"`
	TaskID      uint   `json:"task_id" binding:"required"`
	Format      string `json:"format"`
}
