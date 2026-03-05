package repository

import (
	"database/sql"
	"ecommerceproduct02/internal/model"
)

type CategoryRepository struct { db *sql.DB }

func NewCategoryRepository(db *sql.DB) *CategoryRepository { return &CategoryRepository{db: db} }

func (r *CategoryRepository) ListAll() ([]model.Category, error) {
	rows, err := r.db.Query("SELECT id, name, parent_id, created_at FROM categories ORDER BY name")
	if err != nil { return nil, err }
	defer rows.Close()
	var cats []model.Category
	for rows.Next() {
		var c model.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.ParentID, &c.CreatedAt); err != nil { continue }
		cats = append(cats, c)
	}
	return cats, nil
}

func (r *CategoryRepository) FindByID(id int64) (*model.Category, error) {
	var c model.Category
	err := r.db.QueryRow("SELECT id, name, parent_id, created_at FROM categories WHERE id = ?", id).Scan(&c.ID, &c.Name, &c.ParentID, &c.CreatedAt)
	if err != nil { return nil, err }
	return &c, nil
}
