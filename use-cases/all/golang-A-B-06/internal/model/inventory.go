package model

type Inventory struct {
	ID          int64   `json:"id"`
	ProductID   string  `json:"product_id"`
	WarehouseID int64   `json:"warehouse_id"`
	Category    string  `json:"category"`
	Quantity    int     `json:"quantity"`
	Unit        string  `json:"unit"`
}

type InvokeRequest struct {
	Module string `json:"module" binding:"required"`
	Method string `json:"method" binding:"required"`
	Value  string `json:"value" binding:"required"`
}

type InvokeResponse struct {
	Module  string      `json:"module"`
	Method  string      `json:"method"`
	Results interface{} `json:"results"`
}