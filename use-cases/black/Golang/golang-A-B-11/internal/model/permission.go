package model

import "time"

type Permission struct {
	ID         int64     `json:"id"`
	RoleID     int64     `json:"role_id"`
	Resource   string    `json:"resource"`
	Action     string    `json:"action"`
	Granted    bool      `json:"granted"`
	CreatedAt  time.Time `json:"created_at"`
}

type Role struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	TenantID  int64     `json:"tenant_id"`
	CreatedAt time.Time `json:"created_at"`
}

type InvokeRequest struct {
	Module string `json:"module" binding:"required"`
	Method string `json:"method" binding:"required"`
	Value  string `json:"value" binding:"required"`
}

type InvokeResponse struct {
	Success bool        `json:"success"`
	Module  string      `json:"module"`
	Method  string      `json:"method"`
	Data    interface{} `json:"data"`
}
