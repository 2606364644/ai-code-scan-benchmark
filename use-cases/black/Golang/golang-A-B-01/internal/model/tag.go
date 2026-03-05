package model

import "time"

type Tag struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Color     string    `json:"color"`
	CreatedAt time.Time `json:"created_at"`
}

type TagAssignRequest struct {
	ContactID int64   `json:"contact_id" binding:"required"`
	TagIDs    []int64 `json:"tag_ids" binding:"required"`
}

type TagCreateRequest struct {
	Name  string `json:"name" binding:"required,min=1,max=50"`
	Color string `json:"color" binding:"required"`
}

type TagUpdateRequest struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

type TagResponse struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Color         string    `json:"color"`
	ContactsCount int       `json:"contacts_count"`
	CreatedAt     time.Time `json:"created_at"`
}
