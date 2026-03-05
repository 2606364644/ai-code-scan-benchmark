package repository

import (
	"database/sql"
	"fmt"

	"finquery09/internal/model"
)

type AccountRepository struct {
	db *sql.DB
}

func NewAccountRepository(db *sql.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

func (r *AccountRepository) GetByID(id int64) (*model.Account, error) {
	row := r.db.QueryRow(
		"SELECT id, owner_id, account_no, type, balance, currency, is_active, created_at, updated_at FROM accounts WHERE id=?",
		id,
	)
	account := &model.Account{}
	err := row.Scan(
		&account.ID, &account.OwnerID, &account.AccountNo, &account.Type,
		&account.Balance, &account.Currency, &account.IsActive, &account.CreatedAt, &account.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("account not found: %w", err)
	}
	return account, nil
}

func (r *AccountRepository) ListByOwner(ownerID int64) ([]model.Account, error) {
	rows, err := r.db.Query(
		"SELECT id, owner_id, account_no, type, balance, currency, is_active, created_at, updated_at FROM accounts WHERE owner_id=?",
		ownerID,
	)
	if err != nil {
		return nil, fmt.Errorf("list query failed: %w", err)
	}
	defer rows.Close()

	var accounts []model.Account
	for rows.Next() {
		var a model.Account
		if err := rows.Scan(&a.ID, &a.OwnerID, &a.AccountNo, &a.Type, &a.Balance, &a.Currency, &a.IsActive, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		accounts = append(accounts, a)
	}
	return accounts, nil
}

func (r *AccountRepository) GetActiveAccounts() ([]model.Account, error) {
	rows, err := r.db.Query(
		"SELECT id, owner_id, account_no, type, balance, currency, is_active, created_at, updated_at FROM accounts WHERE is_active=?",
		true,
	)
	if err != nil {
		return nil, fmt.Errorf("active accounts query failed: %w", err)
	}
	defer rows.Close()

	var accounts []model.Account
	for rows.Next() {
		var a model.Account
		if err := rows.Scan(&a.ID, &a.OwnerID, &a.AccountNo, &a.Type, &a.Balance, &a.Currency, &a.IsActive, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		accounts = append(accounts, a)
	}
	return accounts, nil
}

func (r *AccountRepository) Create(req *model.CreateAccountRequest) (*model.Account, error) {
	result, err := r.db.Exec(
		"INSERT INTO accounts (owner_id, account_no, type, currency, balance, is_active) VALUES (?, ?, ?, ?, 0, true)",
		req.OwnerID, req.AccountNo, req.Type, req.Currency,
	)
	if err != nil {
		return nil, fmt.Errorf("create account failed: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("get last insert id failed: %w", err)
	}
	return r.GetByID(id)
}

func (r *AccountRepository) UpdateBalance(id int64, delta float64) error {
	_, err := r.db.Exec(
		"UPDATE accounts SET balance = balance + ?, updated_at = NOW() WHERE id=?",
		delta, id,
	)
	if err != nil {
		return fmt.Errorf("update balance failed: %w", err)
	}
	return nil
}

func (r *AccountRepository) GetStats(id int64) (*model.AccountStats, error) {
	stats := &model.AccountStats{AccountID: id}
	row := r.db.QueryRow(
		"SELECT COUNT(*), COALESCE(SUM(CASE WHEN amount>0 THEN amount ELSE 0 END),0), COALESCE(SUM(CASE WHEN amount<0 THEN ABS(amount) ELSE 0 END),0), COALESCE(AVG(ABS(amount)),0), MAX(created_at) FROM transactions WHERE account_id=?",
		id,
	)
	var lastTx sql.NullString
	if err := row.Scan(&stats.TxCount, &stats.TotalIn, &stats.TotalOut, &stats.AvgTxAmount, &lastTx); err != nil {
		return nil, fmt.Errorf("stats query failed: %w", err)
	}
	if lastTx.Valid {
		stats.LastTxAt = lastTx.String
	}
	return stats, nil
}

func (r *AccountRepository) Deactivate(id int64) error {
	_, err := r.db.Exec("UPDATE accounts SET is_active=false, updated_at=NOW() WHERE id=?", id)
	if err != nil {
		return fmt.Errorf("deactivate failed: %w", err)
	}
	return nil
}
