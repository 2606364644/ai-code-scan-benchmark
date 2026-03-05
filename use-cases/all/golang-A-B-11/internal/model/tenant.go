package model

import "time"

type Tenant struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Code      string    `json:"code"`
	Status    int       `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type TenantRoleSummary struct {
	TenantID    int64  `json:"tenant_id"`
	TenantName  string `json:"tenant_name"`
	RoleCount   int    `json:"role_count"`
	ActiveRoles int    `json:"active_roles"`
}

type DispatchRequest struct {
	Action string `json:"action" binding:"required"`
	Value  string `json:"value" binding:"required"`
	Extra  string `json:"extra"`
}

type DispatchResponse struct {
	Success bool        `json:"success"`
	Action  string      `json:"action"`
	Data    interface{} `json:"data"`
}
