package repository

import (
	"database/sql"
	"fmt"

	"behaviorlog10/internal/model"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetByID(id int64) (*model.UserProfile, error) {
	row := r.db.QueryRow(
		"SELECT id, username, email, role, is_active, created_at, updated_at FROM users WHERE id=?",
		id,
	)
	u := &model.UserProfile{}
	if err := row.Scan(&u.ID, &u.Username, &u.Email, &u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt); err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}
	return u, nil
}

func (r *UserRepository) List() ([]model.UserProfile, error) {
	rows, err := r.db.Query(
		"SELECT id, username, email, role, is_active, created_at, updated_at FROM users WHERE is_active=?",
		true,
	)
	if err != nil {
		return nil, fmt.Errorf("list users failed: %w", err)
	}
	defer rows.Close()

	var users []model.UserProfile
	for rows.Next() {
		var u model.UserProfile
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}
