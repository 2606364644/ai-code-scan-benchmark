package model

import "time"

type BehaviorLog struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Action    string    `json:"action"`
	Resource  string    `json:"resource"`
	IPAddress string    `json:"ip_address"`
	UserAgent string    `json:"user_agent"`
	CreatedAt time.Time `json:"created_at"`
}

type LogSearchRequest struct {
	OpType       string `json:"op_type" binding:"required"`
	SelectFields string `json:"select_fields"`
	UserID       int64  `json:"user_id"`
	Action       string `json:"action"`
	StartTime    string `json:"start_time"`
	EndTime      string `json:"end_time"`
}

type LogSearchResponse struct {
	Success bool        `json:"success"`
	OpType  string      `json:"op_type"`
	Data    interface{} `json:"data"`
	Total   int         `json:"total"`
}
