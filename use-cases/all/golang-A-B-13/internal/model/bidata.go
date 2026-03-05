package model

import "time"

type BIData struct {
	ID        int64     `json:"id"`
	Type      string    `json:"type"`
	Metric    string    `json:"metric"`
	Value     float64   `json:"value"`
	Dimension string    `json:"dimension"`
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

type DataFilter struct {
	Type      string `json:"type"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	Limit     int    `json:"limit"`
}
