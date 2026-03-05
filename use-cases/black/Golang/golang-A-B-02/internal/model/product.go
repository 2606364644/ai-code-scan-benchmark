package model

import "time"

type Product struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	Price      float64   `json:"price"`
	Stock      int       `json:"stock"`
	CategoryID int64     `json:"category_id"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

type ProductSortRequest struct {
	OpType    string `json:"op_type" binding:"required"`
	SortField string `json:"sort_field"`
	Keyword   string `json:"keyword"`
	Page      int    `json:"page"`
	PageSize  int    `json:"page_size"`
}

type ProductResponse struct {
	Success bool      `json:"success"`
	Data    []Product `json:"data,omitempty"`
	Total   int       `json:"total"`
	Error   string    `json:"error,omitempty"`
}

type ProductCreateRequest struct {
	Name       string  `json:"name" binding:"required"`
	Price      float64 `json:"price" binding:"required"`
	Stock      int     `json:"stock"`
	CategoryID int64   `json:"category_id"`
}
