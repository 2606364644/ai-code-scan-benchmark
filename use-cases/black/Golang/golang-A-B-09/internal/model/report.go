package model

import "time"

type ReportType string

const (
	ReportTypeMonthly   ReportType = "monthly"
	ReportTypeQuarterly ReportType = "quarterly"
	ReportTypeAnnual    ReportType = "annual"
	ReportTypeCustom    ReportType = "custom"
)

type ReportRequest struct {
	Title      string     `json:"title" binding:"required"`
	Type       ReportType `json:"type" binding:"required"`
	AccountID  int64      `json:"account_id"`
	StartDate  string     `json:"start_date"`
	EndDate    string     `json:"end_date"`
	Format     string     `json:"format"`
	IncludeTax bool       `json:"include_tax"`
}

type ReportMeta struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Type        ReportType `json:"type"`
	CreatedBy   int64      `json:"created_by"`
	Format      string     `json:"format"`
	RowCount    int        `json:"row_count"`
	GeneratedAt time.Time  `json:"generated_at"`
}

type ReportResult struct {
	Meta    *ReportMeta            `json:"meta"`
	Data    []map[string]interface{} `json:"data"`
	Summary map[string]interface{} `json:"summary"`
}
