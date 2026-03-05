package model

import "time"

const (
	AuditActionCreate  = "create"
	AuditActionUpdate  = "update"
	AuditActionDelete  = "delete"
	AuditActionArchive = "archive"
	AuditActionView    = "view"
)

var AllowedAuditActions = map[string]bool{
	"create": true, "update": true, "delete": true,
	"archive": true, "view": true,
}

type AuditLog struct {
	ID           uint      `gorm:"primarykey" json:"id"`
	TenantID     string    `gorm:"size:64;not null;index" json:"tenant_id"`
	UserID       string    `gorm:"size:64;not null" json:"user_id"`
	Action       string    `gorm:"size:32;not null" json:"action"`
	ResourceID   uint      `gorm:"not null" json:"resource_id"`
	ResourceType string    `gorm:"size:32;not null" json:"resource_type"`
	Detail       string    `gorm:"size:1024" json:"detail"`
	IPAddress    string    `gorm:"size:45" json:"ip_address"`
	CreatedAt    time.Time `json:"created_at"`
}
