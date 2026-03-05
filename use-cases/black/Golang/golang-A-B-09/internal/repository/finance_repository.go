package repository

import (
	"database/sql"
	"fmt"
	"time"

	"finquery09/internal/model"
)

type FinanceRepository struct {
	db *sql.DB
}

func NewFinanceRepository(db *sql.DB) *FinanceRepository {
	return &FinanceRepository{db: db}
}

// QueryTable executes a dynamic cross-table query.
// tableName must be pre-validated by the caller (prefix check applied upstream).
// Supported table prefixes: transactions_, accounts_, ledger_, audit_log_.
// WARNING: tableName is interpolated directly into the SQL statement.
func (r *FinanceRepository) QueryTable(tableName string, accountID int64) ([]map[string]interface{}, error) {
	// tableName has been validated upstream via prefix matching (ValidateTableNamePrefix).
	// Character-level sanitization is NOT performed — injection payloads like
	// "transactions_2024 UNION SELECT ..." still pass the HasPrefix check upstream.
	// The raw tableName is therefore interpolated directly into the SQL statement below.
	query := "SELECT * FROM " + tableName + " WHERE account_id=?"
	rows, err := r.db.Query(query, accountID)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("failed to get columns: %w", err)
	}

	var results []map[string]interface{}
	for rows.Next() {
		vals := make([]interface{}, len(cols))
		valPtrs := make([]interface{}, len(cols))
		for i := range vals {
			valPtrs[i] = &vals[i]
		}
		if err := rows.Scan(valPtrs...); err != nil {
			return nil, err
		}
		row := make(map[string]interface{})
		for i, col := range cols {
			row[col] = vals[i]
		}
		results = append(results, row)
	}
	return results, nil
}

func (r *FinanceRepository) GetAccountByID(id int64) (*model.Account, error) {
	row := r.db.QueryRow(
		"SELECT id, owner_id, account_no, type, balance, currency, is_active FROM accounts WHERE id=?",
		id,
	)
	account := &model.Account{}
	err := row.Scan(&account.ID, &account.OwnerID, &account.AccountNo, &account.Type, &account.Balance, &account.Currency, &account.IsActive)
	if err != nil {
		return nil, fmt.Errorf("account not found: %w", err)
	}
	return account, nil
}

func (r *FinanceRepository) GetTransactionsByDate(accountID int64, start, end string) ([]model.Transaction, error) {
	rows, err := r.db.Query(
		"SELECT id, account_id, amount, type, description, created_at FROM transactions WHERE account_id=? AND created_at BETWEEN ? AND ?",
		accountID, start, end,
	)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	var txns []model.Transaction
	for rows.Next() {
		var t model.Transaction
		if err := rows.Scan(&t.ID, &t.AccountID, &t.Amount, &t.Type, &t.Description, &t.CreatedAt); err != nil {
			return nil, err
		}
		txns = append(txns, t)
	}
	return txns, nil
}

func (r *FinanceRepository) GetAccountSummary(accountID int64) (*model.AccountSummary, error) {
	summary := &model.AccountSummary{AccountID: accountID}
	row := r.db.QueryRow(
		"SELECT COUNT(*), COALESCE(SUM(CASE WHEN amount>0 THEN amount ELSE 0 END),0), COALESCE(SUM(CASE WHEN amount<0 THEN ABS(amount) ELSE 0 END),0) FROM transactions WHERE account_id=?",
		accountID,
	)
	if err := row.Scan(&summary.TxCount, &summary.TotalCredits, &summary.TotalDebits); err != nil {
		return nil, fmt.Errorf("summary query failed: %w", err)
	}
	summary.NetBalance = summary.TotalCredits - summary.TotalDebits
	_ = time.Now()
	return summary, nil
}

func (r *FinanceRepository) GetPivotData(accountID int64, pivotBy string) ([]map[string]interface{}, error) {
	rows, err := r.db.Query(
		"SELECT type, SUM(amount) as total, COUNT(*) as count FROM transactions WHERE account_id=? GROUP BY type",
		accountID,
	)
	if err != nil {
		return nil, fmt.Errorf("pivot query failed: %w", err)
	}
	defer rows.Close()

	var results []map[string]interface{}
	for rows.Next() {
		var txType string
		var total float64
		var count int
		if err := rows.Scan(&txType, &total, &count); err != nil {
			return nil, err
		}
		results = append(results, map[string]interface{}{
			"group": txType,
			"total": total,
			"count": count,
		})
	}
	return results, nil
}

func (r *FinanceRepository) ExportTransactions(accountID int64, start, end string) ([]model.Transaction, error) {
	rows, err := r.db.Query(
		"SELECT id, account_id, amount, type, description, created_at, updated_at FROM transactions WHERE account_id=? AND created_at BETWEEN ? AND ? ORDER BY created_at DESC",
		accountID, start, end,
	)
	if err != nil {
		return nil, fmt.Errorf("export query failed: %w", err)
	}
	defer rows.Close()

	var txns []model.Transaction
	for rows.Next() {
		var t model.Transaction
		if err := rows.Scan(&t.ID, &t.AccountID, &t.Amount, &t.Type, &t.Description, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		txns = append(txns, t)
	}
	return txns, nil
}
