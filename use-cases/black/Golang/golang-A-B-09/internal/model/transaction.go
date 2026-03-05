package model

import "time"

type Transaction struct {
	ID          int64     `json:"id"`
	AccountID   int64     `json:"account_id"`
	Amount      float64   `json:"amount"`
	Type        string    `json:"type"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type FinanceQueryRequest struct {
	OpType    string `json:"op_type" binding:"required"`
	TableName string `json:"table_name"`
	AccountID int64  `json:"account_id"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	Format    string `json:"format"`
	PivotBy   string `json:"pivot_by"`
}

type FinanceQueryResponse struct {
	Success bool        `json:"success"`
	OpType  string      `json:"op_type"`
	Data    interface{} `json:"data"`
	Total   int         `json:"total"`
}

type AccountSummary struct {
	AccountID    int64   `json:"account_id"`
	TotalCredits float64 `json:"total_credits"`
	TotalDebits  float64 `json:"total_debits"`
	NetBalance   float64 `json:"net_balance"`
	TxCount      int     `json:"tx_count"`
}

type TransactionFilter struct {
	AccountID   int64   `json:"account_id"`
	Type        string  `json:"type"`
	MinAmount   float64 `json:"min_amount"`
	MaxAmount   float64 `json:"max_amount"`
	StartDate   string  `json:"start_date"`
	EndDate     string  `json:"end_date"`
	Page        int     `json:"page"`
	PageSize    int     `json:"page_size"`
}

type PagedTransactions struct {
	Items    []Transaction `json:"items"`
	Total    int           `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"page_size"`
}

type ExportRequest struct {
	AccountID int64  `json:"account_id" binding:"required"`
	StartDate string `json:"start_date" binding:"required"`
	EndDate   string `json:"end_date" binding:"required"`
	Format    string `json:"format"`
}
