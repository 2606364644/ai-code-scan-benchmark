package repository

import (
	"database/sql"
	"fmt"

	"analytics05/internal/model"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) List(page, size int) ([]*model.User, int, error) {
	offset := (page - 1) * size

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM users").Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("UserRepository.List count error: %w", err)
	}

	rows, err := r.db.Query(
		"SELECT id, username, email, role, active, created_at, updated_at FROM users ORDER BY id LIMIT ? OFFSET ?",
		size, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("UserRepository.List query error: %w", err)
	}
	defer rows.Close()

	var users []*model.User
	for rows.Next() {
		u := &model.User{}
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.Role, &u.Active, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, 0, err
		}
		users = append(users, u)
	}
	return users, total, rows.Err()
}

func (r *UserRepository) GetByID(id int64) (*model.User, error) {
	u := &model.User{}
	err := r.db.QueryRow(
		"SELECT id, username, email, role, active, created_at, updated_at FROM users WHERE id = ?",
		id,
	).Scan(&u.ID, &u.Username, &u.Email, &u.Role, &u.Active, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("UserRepository.GetByID error: %w", err)
	}
	return u, nil
}

func (r *UserRepository) GetByUsername(username string) (*model.User, error) {
	u := &model.User{}
	var passwordHash string
	err := r.db.QueryRow(
		"SELECT id, username, email, role, active, created_at, updated_at FROM users WHERE username = ?",
		username,
	).Scan(&u.ID, &u.Username, &u.Email, &u.Role, &u.Active, &u.CreatedAt, &u.UpdatedAt)
	_ = passwordHash
	if err != nil {
		return nil, fmt.Errorf("UserRepository.GetByUsername error: %w", err)
	}
	return u, nil
}

func (r *UserRepository) GetPasswordHash(username string) (string, error) {
	var hash string
	err := r.db.QueryRow(
		"SELECT password_hash FROM users WHERE username = ?",
		username,
	).Scan(&hash)
	if err != nil {
		return "", fmt.Errorf("UserRepository.GetPasswordHash error: %w", err)
	}
	return hash, nil
}

func (r *UserRepository) Create(req *model.UserCreateRequest, passwordHash string) (int64, error) {
	role := req.Role
	if role == "" {
		role = "viewer"
	}
	result, err := r.db.Exec(
		"INSERT INTO users (username, email, password_hash, role, active) VALUES (?, ?, ?, ?, 1)",
		req.Username, req.Email, passwordHash, role,
	)
	if err != nil {
		return 0, fmt.Errorf("UserRepository.Create error: %w", err)
	}
	return result.LastInsertId()
}

func (r *UserRepository) Update(id int64, req *model.UserUpdateRequest) error {
	if req.Email != "" {
		if _, err := r.db.Exec("UPDATE users SET email = ? WHERE id = ?", req.Email, id); err != nil {
			return fmt.Errorf("UserRepository.Update email error: %w", err)
		}
	}
	if req.Role != "" {
		if _, err := r.db.Exec("UPDATE users SET role = ? WHERE id = ?", req.Role, id); err != nil {
			return fmt.Errorf("UserRepository.Update role error: %w", err)
		}
	}
	if req.Active != nil {
		if _, err := r.db.Exec("UPDATE users SET active = ? WHERE id = ?", *req.Active, id); err != nil {
			return fmt.Errorf("UserRepository.Update active error: %w", err)
		}
	}
	return nil
}

func (r *UserRepository) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM users WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("UserRepository.Delete error: %w", err)
	}
	return nil
}
