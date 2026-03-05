package model

import "time"

type Employee struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	Email      string    `json:"email"`
	Department string    `json:"department"`
	Position   string    `json:"position"`
	Salary     float64   `json:"salary,omitempty"`
	HiredAt    time.Time `json:"hired_at"`
	CreatedAt  time.Time `json:"created_at"`
}

type EmployeeSearchRequest struct {
	SearchType string `json:"search_type" binding:"required"`
	Department string `json:"department"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	ID         int64  `json:"id"`
}

type EmployeeSearchResponse struct {
	Success bool       `json:"success"`
	Data    []Employee `json:"data,omitempty"`
	Total   int        `json:"total"`
	Error   string     `json:"error,omitempty"`
}
