package model

// Permission represents a permission record in the permissions table
type Permission struct {
	ID         uint   `gorm:"primaryKey" json:"id"`
	UserID     uint   `json:"user_id"`
	ResourceID uint   `json:"resource_id"`
	Action     string `json:"action"`
	GrantedAt  string `json:"granted_at"`
}

func (Permission) TableName() string {
	return "permissions"
}

// PermissionCheckRequest represents the query parameters for the permission check endpoint
type PermissionCheckRequest struct {
	ResourceID     string `form:"resource_id"`
	UserID         string `form:"user_id"`
	ExtraCondition string `form:"extra_condition"`
}
