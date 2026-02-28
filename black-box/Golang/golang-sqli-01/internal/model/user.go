package model

import "time"

// User represents a user in the system
type User struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Password  string    `json:"password"`  // Should never be exposed, but included for SQL injection testing
	Role      string    `json:"role"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UserSearchRequest represents search parameters
type UserSearchRequest struct {
	Username string `json:"username" form:"username"`
	Email    string `json:"email" form:"email"`
	Role     string `json:"role" form:"role"`
	Status   string `json:"status" form:"status"`
	OrderBy  string `json:"orderBy" form:"orderBy"`
	Limit    int    `json:"limit" form:"limit"`
}

// UserFilterRequest represents complex filter parameters
type UserFilterRequest struct {
	Conditions map[string]string `json:"conditions"`
	SortBy     string            `json:"sortBy"`
	SortOrder  string            `json:"sortOrder"`
	Page       int               `json:"page"`
	PageSize   int               `json:"pageSize"`
}
