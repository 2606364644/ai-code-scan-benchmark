package model

// AuditLog represents a log entry in the logs_xxx series tables
type AuditLog struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	UserID    uint   `json:"user_id"`
	Action    string `json:"action"`
	Detail    string `json:"detail"`
	CreatedAt string `json:"created_at"`
}

// LogQueryRequest represents the query parameters for the log query endpoint
type LogQueryRequest struct {
	Module     string `form:"module"`
	DateSuffix string `form:"date_suffix"`
	Start      string `form:"start"`
	End        string `form:"end"`
}
