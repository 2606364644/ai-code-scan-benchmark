package repository

import (
	"database/sql"
	"fmt"
	"sqlinjection01/internal/model"
)

// UserRepository handles database operations for users
// SINK POINT: This is where SQL queries are executed
// NO PROTECTION: All queries use direct string concatenation
type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

// FindByUsername searches users by username
// SINK POINT - SQL INJECTION VULNERABILITY
// The username parameter is concatenated directly into SQL query
func (ur *UserRepository) FindByUsername(username string) ([]model.User, error) {
	// Direct string concatenation - VULNERABLE!
	query := "SELECT id, username, email, password, role, status, created_at, updated_at FROM users WHERE username LIKE '%" + username + "%'"

	// Execute the vulnerable query
	rows, err := ur.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("query execution failed: %v (SQL: %s)", err, query)
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var user model.User
		err := rows.Scan(&user.ID, &user.Username, &user.Email, &user.Password,
			&user.Role, &user.Status, &user.CreatedAt, &user.UpdatedAt)
		if err != nil {
			continue
		}
		users = append(users, user)
	}

	return users, nil
}

