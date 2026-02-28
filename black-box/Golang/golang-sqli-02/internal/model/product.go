package model

import "time"

// Product represents a product in the system
type Product struct {
	ID          int       `gorm:"primaryKey" json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	Category    string    `json:"category"`
	Stock       int       `json:"stock"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ProductListRequest represents list parameters
type ProductListRequest struct {
	Category string `form:"category"`
	Status   string `form:"status"`
	SortBy   string `form:"sortBy"`   // Field to sort by
	Order    string `form:"order"`    // ASC or DESC
	MinPrice float64 `form:"minPrice"`
	MaxPrice float64 `form:"maxPrice"`
	Limit    int    `form:"limit"`
	Page     int    `form:"page"`
}

// ProductSearchRequest represents search parameters
type ProductSearchRequest struct {
	Keyword  string `form:"keyword"`
	Category string `form:"category"`
	SortBy   string `form:"sortBy"`
	Order    string `form:"order"`
}

// ProductFilterRequest represents complex filter parameters
type ProductFilterRequest struct {
	Filters   map[string]interface{} `json:"filters"`
	SortBy    string                 `json:"sortBy"`
	SortOrder string                 `json:"sortOrder"`
	GroupBy   string                 `json:"groupBy"`
	Page      int                    `json:"page"`
	PageSize  int                    `json:"pageSize"`
}
