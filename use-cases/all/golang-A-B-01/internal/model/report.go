package model

import "time"

type ReportType string

const (
	ReportTypeContacts ReportType = "contacts"
	ReportTypeTags     ReportType = "tags"
	ReportTypeActivity ReportType = "activity"
)

type ReportRequest struct {
	Type      ReportType `json:"type" binding:"required"`
	StartDate time.Time  `json:"start_date"`
	EndDate   time.Time  `json:"end_date"`
	GroupBy   string     `json:"group_by"`
}

type ReportSummary struct {
	Period      string         `json:"period"`
	Metrics     map[string]int `json:"metrics"`
	GeneratedAt time.Time      `json:"generated_at"`
}

type ReportResponse struct {
	Success  bool          `json:"success"`
	Type     ReportType    `json:"type"`
	Summary  ReportSummary `json:"summary"`
	Error    string        `json:"error,omitempty"`
}

type ActivityRecord struct {
	ID         int64     `json:"id"`
	ContactID  int64     `json:"contact_id"`
	ActionType string    `json:"action_type"`
	Details    string    `json:"details"`
	PerformedBy int64    `json:"performed_by"`
	CreatedAt  time.Time `json:"created_at"`
}
