package repository

import (
	"database/sql"
	"time"
	"crmcontact01/internal/model"
)

type UserRepository struct { db *sql.DB }

func NewUserRepository(db *sql.DB) *UserRepository { return &UserRepository{db: db} }

func (r *UserRepository) FindByUsername(username string) (*model.User, error) {
	var u model.User
	err := r.db.QueryRow("SELECT id, username, email, password_hash, role, is_active, last_login_at, created_at FROM users WHERE username = ? AND is_active = 1", username).Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.Role, &u.IsActive, &u.LastLoginAt, &u.CreatedAt)
	if err != nil { return nil, err }
	return &u, nil
}

func (r *UserRepository) FindByID(id int64) (*model.User, error) {
	var u model.User
	err := r.db.QueryRow("SELECT id, username, email, password_hash, role, is_active, last_login_at, created_at FROM users WHERE id = ?", id).Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.Role, &u.IsActive, &u.LastLoginAt, &u.CreatedAt)
	if err != nil { return nil, err }
	return &u, nil
}

func (r *UserRepository) UpdateLastLogin(userID int64) error {
	now := time.Now()
	_, err := r.db.Exec("UPDATE users SET last_login_at = ? WHERE id = ?", now, userID)
	return err
}

func (r *UserRepository) Create(username, email, passwordHash, role string) (int64, error) {
	result, err := r.db.Exec("INSERT INTO users (username, email, password_hash, role, is_active) VALUES (?, ?, ?, ?, 1)", username, email, passwordHash, role)
	if err != nil { return 0, err }
	return result.LastInsertId()
}

func (r *UserRepository) ExistsUsername(username string) (bool, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM users WHERE username = ?", username).Scan(&count)
	return count > 0, err
}
