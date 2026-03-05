package model

import "time"

const (
	ReportStatusDraft     = "draft"
	ReportStatusGenerated = "generated"
	ReportStatusArchived  = "archived"

	ReportFormatPDF  = "pdf"
	ReportFormatHTML = "html"
	ReportFormatCSV  = "csv"
)

var AllowedReportFormats = map[string]bool{
	ReportFormatPDF:  true,
	ReportFormatHTML: true,
	ReportFormatCSV:  true,
}

var AuditOperationMap = map[string]string{
	"export":    "ProcessExport",
	"summarize": "ProcessSummarize",
}

var AllowedAuditOperations = map[string]bool{
	"export":    true,
	"summarize": true,
}

type AuditReport struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	TenantID    string    `gorm:"size:64;not null;index" json:"tenant_id"`
	OperatorID  string    `gorm:"size:64" json:"operator_id"`
	Title       string    `gorm:"size:256;not null" json:"title"`
	Format      string    `gorm:"size:16;default:pdf" json:"format"`
	Status      string    `gorm:"size:32;default:draft" json:"status"`
	SourceJobID uint      `gorm:"default:0" json:"source_job_id"`
	OutputPath  string    `gorm:"size:512" json:"output_path,omitempty"`
	Summary     string    `gorm:"type:text" json:"summary,omitempty"`
	GeneratedAt *time.Time `json:"generated_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateReportRequest struct {
	TenantID    string `json:"tenant_id" binding:"required"`
	OperatorID  string `json:"operator_id"`
	Title       string `json:"title" binding:"required"`
	Format      string `json:"format"`
	SourceJobID uint   `json:"source_job_id"`
}

type AuditOperationRequest struct {
	TenantID    string `json:"tenant_id" binding:"required"`
	OperatorID  string `json:"operator_id"`
	Operation   string `json:"operation" binding:"required"`
	JobID       uint   `json:"job_id" binding:"required"`
}
