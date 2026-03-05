package model

import "time"

type TenantData struct {
	ID        int64     `json:"id"`
	TenantID  int64     `json:"tenant_id"`
	Key       string    `json:"key"`
	Value     string    `json:"value"`
	Category  string    `json:"category"`
	CreatedAt time.Time `json:"created_at"`
}

type TenantQueryRequest struct {
	OpType     string `json:"op_type" binding:"required"`
	JoinClause string `json:"join_clause"`
	TenantID   int64  `json:"tenant_id"`
}

type TenantQueryResponse struct {
	Success bool        `json:"success"`
	OpType  string      `json:"op_type"`
	Data    interface{} `json:"data"`
	Total   int         `json:"total"`
}
