package model

import "time"

type AuditLog struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	TenantID   int64     `json:"tenant_id"`
	Action     string    `json:"action"`
	Resource   string    `json:"resource"`
	Result     string    `json:"result"`
	IP         string    `json:"ip"`
	CreatedAt  time.Time `json:"created_at"`
}

type AuditQuery struct {
	TenantID  int64  `json:"tenant_id" form:"tenant_id"`
	UserID    int64  `json:"user_id" form:"user_id"`
	Action    string `json:"action" form:"action"`
	StartDate string `json:"start_date" form:"start_date"`
	EndDate   string `json:"end_date" form:"end_date"`
	Page      int    `json:"page" form:"page"`
	PageSize  int    `json:"page_size" form:"page_size"`
}

type AuditLogResponse struct {
	Total int64      `json:"total"`
	Page  int        `json:"page"`
	Data  []AuditLog `json:"data"`
}
