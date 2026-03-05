package model

import "time"

type ExportRequest struct {
	Format    string `json:"format" binding:"required"`
	ReportID  string `json:"report_id"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	Filters   map[string]string `json:"filters"`
}

type ExportRecord struct {
	ID         int64     `json:"id"`
	Format     string    `json:"format"`
	Status     string    `json:"status"`
	FilePath   string    `json:"file_path,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
	Error      string    `json:"error,omitempty"`
}

type ExportResult struct {
	RecordID int64  `json:"record_id"`
	Format   string `json:"format"`
	URL      string `json:"url,omitempty"`
	RowCount int    `json:"row_count"`
}
