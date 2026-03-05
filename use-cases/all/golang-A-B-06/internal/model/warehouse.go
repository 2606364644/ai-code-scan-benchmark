package model

type Warehouse struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Location string `json:"location"`
	Capacity int    `json:"capacity"`
}

type StockRecord struct {
	ID          int64  `json:"id"`
	InventoryID int64  `json:"inventory_id"`
	ChangeType  string `json:"change_type"`
	Quantity    int    `json:"quantity"`
	Remark      string `json:"remark"`
}