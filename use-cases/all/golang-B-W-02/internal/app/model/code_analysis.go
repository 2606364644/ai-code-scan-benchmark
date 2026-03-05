package model

import "time"

const (
	AnalysisStatusPending  = "pending"
	AnalysisStatusRunning  = "running"
	AnalysisStatusDone     = "done"
	AnalysisStatusFailed   = "failed"

	MaxSourceFileSize = 10 * 1024 * 1024
	MaxAnalysisTimeout = 300
)

var AllowedLanguages = map[string]bool{
	"go":         true,
	"python":     true,
	"javascript": true,
	"typescript": true,
	"java":       true,
}

var LanguageToolMap = map[string]string{
	"go":         "https://health.internal/check/go",
	"python":     "https://health.internal/check/python",
	"javascript": "https://health.internal/check/javascript",
	"typescript": "https://health.internal/check/typescript",
	"java":       "https://health.internal/check/java",
}

var AllowedSeverityLevels = map[string]bool{
	"error":   true,
	"warning": true,
	"info":    true,
}

type AnalysisTask struct {
	ID           uint      `gorm:"primarykey" json:"id"`
	TenantID     string    `gorm:"size:64;not null;index" json:"tenant_id"`
	ProjectName  string    `gorm:"size:128;not null" json:"project_name"`
	Language     string    `gorm:"size:32;not null" json:"language"`
	SourceDir    string    `gorm:"size:512;not null" json:"source_dir"`
	ConfigFile   string    `gorm:"size:512" json:"config_file,omitempty"`
	Status       string    `gorm:"size:32;default:pending" json:"status"`
	ResultPath   string    `gorm:"size:512" json:"result_path,omitempty"`
	IssueCount   int       `gorm:"default:0" json:"issue_count"`
	ErrorMsg     string    `gorm:"size:512" json:"error_msg,omitempty"`
	StartedAt    *time.Time `json:"started_at"`
	FinishedAt   *time.Time `json:"finished_at"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type AnalysisIssue struct {
	ID         uint   `gorm:"primarykey" json:"id"`
	TaskID     uint   `gorm:"not null;index" json:"task_id"`
	FilePath   string `gorm:"size:512" json:"file_path"`
	Line       int    `json:"line"`
	Column     int    `json:"column"`
	Severity   string `gorm:"size:32" json:"severity"`
	RuleID     string `gorm:"size:64" json:"rule_id"`
	Message    string `gorm:"size:1024" json:"message"`
}

type CreateAnalysisRequest struct {
	TenantID    string `json:"tenant_id" binding:"required"`
	ProjectName string `json:"project_name" binding:"required"`
	Language    string `json:"language" binding:"required"`
	SourceDir   string `json:"source_dir" binding:"required"`
	ConfigFile  string `json:"config_file"`
}

type AnalysisResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}
