package model

import "time"

type Shipment struct {
	ID          int64     `json:"id"`
	OrderID     int64     `json:"order_id"`
	CarrierID   int64     `json:"carrier_id"`
	Status      string    `json:"status"`
	TrackingNo  string    `json:"tracking_no"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type BatchUpdateRequest struct {
	OpType string `json:"op_type" binding:"required"`
	Clause string `json:"clause"`
	Status string `json:"status"`
}

type BatchUpdateResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}
