package repository

import (
	"database/sql"
	"fmt"

	"finquery09/internal/model"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetByID(id int64) (*model.User, error) {
	row := r.db.QueryRow(
		"SELECT id, username, email, role, department, is_active, last_login_at, created_at, updated_at FROM users WHERE id=?",
		id,
	)
	u := &model.User{}
	err := row.Scan(&u.ID, &u.Username, &u.Email, &u.Role, &u.Department, &u.IsActive, &u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}
	return u, nil
}

func (r *UserRepository) GetByUsername(username string) (*model.User, error) {
	row := r.db.QueryRow(
		"SELECT id, username, email, role, department, is_active, last_login_at, created_at, updated_at FROM users WHERE username=?",
		username,
	)
	u := &model.User{}
	err := row.Scan(&u.ID, &u.Username, &u.Email, &u.Role, &u.Department, &u.IsActive, &u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}
	return u, nil
}

func (r *UserRepository) GetPasswordHash(username string) (string, error) {
	var hash string
	err := r.db.QueryRow("SELECT password_hash FROM users WHERE username=?", username).Scan(&hash)
	if err != nil {
		return "", fmt.Errorf("user not found: %w", err)
	}
	return hash, nil
}

func (r *UserRepository) List(page, pageSize int) ([]model.User, error) {
	rows, err := r.db.Query(
		"SELECT id, username, email, role, department, is_active, last_login_at, created_at, updated_at FROM users ORDER BY id LIMIT ? OFFSET ?",
		pageSize, (page-1)*pageSize,
	)
	if err != nil {
		return nil, fmt.Errorf("list users failed: %w", err)
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.Role, &u.Department, &u.IsActive, &u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func (r *UserRepository) UpdateLastLogin(id int64) error {
	_, err := r.db.Exec("UPDATE users SET last_login_at=NOW() WHERE id=?", id)
	return err
}
