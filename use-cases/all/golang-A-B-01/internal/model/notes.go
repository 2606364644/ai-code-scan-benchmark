package model

import "time"

type Note struct {
	ID        int64     `json:"id"`
	ContactID int64     `json:"contact_id"`
	AuthorID  int64     `json:"author_id"`
	Content   string    `json:"content"`
	NoteType  string    `json:"note_type"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type NoteCreateRequest struct {
	ContactID int64  `json:"contact_id" binding:"required"`
	Content   string `json:"content" binding:"required,min=1,max=2000"`
	NoteType  string `json:"note_type"`
}

type NoteUpdateRequest struct {
	Content  string `json:"content" binding:"required,min=1,max=2000"`
	NoteType string `json:"note_type"`
}

type NoteListResponse struct {
	Success bool   `json:"success"`
	Data    []Note `json:"data"`
	Total   int    `json:"total"`
}
