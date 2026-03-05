package model

import "time"

type AuditAction string

const (
	AuditActionLogin        AuditAction = "login"
	AuditActionLogout       AuditAction = "logout"
	AuditActionQuery        AuditAction = "query"
	AuditActionExport       AuditAction = "export"
	AuditActionCreateUser   AuditAction = "create_user"
	AuditActionUpdateUser   AuditAction = "update_user"
	AuditActionCreateAccount AuditAction = "create_account"
)

type AuditLog struct {
	ID         int64       `json:"id"`
	UserID     int64       `json:"user_id"`
	Action     AuditAction `json:"action"`
	Resource   string      `json:"resource"`
	ResourceID int64       `json:"resource_id"`
	IPAddress  string      `json:"ip_address"`
	UserAgent  string      `json:"user_agent"`
	StatusCode int         `json:"status_code"`
	Detail     string      `json:"detail"`
	CreatedAt  time.Time   `json:"created_at"`
}

type AuditLogFilter struct {
	UserID    int64       `json:"user_id"`
	Action    AuditAction `json:"action"`
	StartDate string      `json:"start_date"`
	EndDate   string      `json:"end_date"`
	Page      int         `json:"page"`
	PageSize  int         `json:"page_size"`
}
