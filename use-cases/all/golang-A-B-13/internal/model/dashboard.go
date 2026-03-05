package model

import "time"

type Dashboard struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	OwnerID     int64     `json:"owner_id"`
	IsPublic    bool      `json:"is_public"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

type Widget struct {
	ID          int64     `json:"id"`
	DashboardID int64     `json:"dashboard_id"`
	Type        string    `json:"type"`
	Title       string    `json:"title"`
	Config      string    `json:"config"`
	CreatedAt   time.Time `json:"created_at"`
}
