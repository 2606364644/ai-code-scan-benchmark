package model

import "time"

type Contact struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Company   string    `json:"company"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ContactSearchRequest struct {
	OpType   string `json:"op_type" binding:"required"`
	Filter   string `json:"filter"`
	Keyword  string `json:"keyword"`
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
}

type ContactSearchResponse struct {
	Success bool       `json:"success"`
	Data    []Contact  `json:"data,omitempty"`
	Total   int        `json:"total"`
	Error   string     `json:"error,omitempty"`
}

type ContactCreateRequest struct {
	Name    string `json:"name" binding:"required"`
	Email   string `json:"email" binding:"required,email"`
	Phone   string `json:"phone"`
	Company string `json:"company"`
}

type ContactUpdateRequest struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
	Company string `json:"company"`
	Status  string `json:"status"`
}

type ContactDeleteResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type ContactExportResponse struct {
	Success bool      `json:"success"`
	Data    []Contact `json:"data"`
	Total   int       `json:"total"`
	Format  string    `json:"format"`
}

type ContactStats struct {
	TotalContacts  int            `json:"total_contacts"`
	ByStatus       map[string]int `json:"by_status"`
	RecentlyAdded  int            `json:"recently_added"`
}

type BatchCreateRequest struct {
	Contacts []ContactCreateRequest `json:"contacts" binding:"required,min=1,max=100"`
}

type BatchCreateResult struct {
	Success   int     `json:"success"`
	Failed    int     `json:"failed"`
	CreatedIDs []int64 `json:"created_ids"`
	Errors    []string `json:"errors,omitempty"`
}
