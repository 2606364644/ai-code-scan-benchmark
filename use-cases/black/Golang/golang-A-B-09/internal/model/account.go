package model

import "time"

type AccountType string

const (
	AccountTypeChecking  AccountType = "checking"
	AccountTypeSavings   AccountType = "savings"
	AccountTypeCredit    AccountType = "credit"
	AccountTypeInvest    AccountType = "investment"
)

type Account struct {
	ID          int64       `json:"id"`
	OwnerID     int64       `json:"owner_id"`
	AccountNo   string      `json:"account_no"`
	Type        AccountType `json:"type"`
	Balance     float64     `json:"balance"`
	Currency    string      `json:"currency"`
	IsActive    bool        `json:"is_active"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

type AccountStats struct {
	AccountID      int64   `json:"account_id"`
	TotalIn        float64 `json:"total_in"`
	TotalOut       float64 `json:"total_out"`
	TxCount        int     `json:"tx_count"`
	AvgTxAmount    float64 `json:"avg_tx_amount"`
	LastTxAt       string  `json:"last_tx_at"`
}

type CreateAccountRequest struct {
	OwnerID   int64       `json:"owner_id" binding:"required"`
	AccountNo string      `json:"account_no" binding:"required"`
	Type      AccountType `json:"type" binding:"required"`
	Currency  string      `json:"currency" binding:"required"`
}

type TransferRequest struct {
	FromAccountID int64   `json:"from_account_id" binding:"required"`
	ToAccountID   int64   `json:"to_account_id" binding:"required"`
	Amount        float64 `json:"amount" binding:"required,gt=0"`
	Description   string  `json:"description"`
}
