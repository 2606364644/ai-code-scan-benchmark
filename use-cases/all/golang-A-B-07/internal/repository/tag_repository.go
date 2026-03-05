package repository

import (
	"database/sql"
	"fmt"

	"cmstag07/internal/model"
)

type TagRepository struct {
	db *sql.DB
}

func NewTagRepository(db *sql.DB) *TagRepository {
	return &TagRepository{db: db}
}

func (r *TagRepository) FindByID(id int64) (*model.Tag, error) {
	var t model.Tag
	err := r.db.QueryRow(
		"SELECT id,name,slug,category,parent_id,sort_order FROM tags WHERE id = ?",
		id,
	).Scan(&t.ID, &t.Name, &t.Slug, &t.Category, &t.ParentID, &t.SortOrder)
	if err != nil {
		return nil, fmt.Errorf("FindByID error: %w", err)
	}
	return &t, nil
}

func (r *TagRepository) ListAll() ([]model.Tag, error) {
	rows, err := r.db.Query(
		"SELECT id,name,slug,category,parent_id,sort_order FROM tags ORDER BY sort_order,name",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []model.Tag
	for rows.Next() {
		var t model.Tag
		if err := rows.Scan(&t.ID, &t.Name, &t.Slug, &t.Category, &t.ParentID, &t.SortOrder); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, rows.Err()
}

func (r *TagRepository) FindByName(name string) (*model.Tag, error) {
	var t model.Tag
	err := r.db.QueryRow(
		"SELECT id,name,slug,category,parent_id,sort_order FROM tags WHERE name = ?",
		name,
	).Scan(&t.ID, &t.Name, &t.Slug, &t.Category, &t.ParentID, &t.SortOrder)
	if err != nil {
		return nil, fmt.Errorf("FindByName error: %w", err)
	}
	return &t, nil
}

func (r *TagRepository) FindByCategory(category string) ([]model.Tag, error) {
	rows, err := r.db.Query(
		"SELECT id,name,slug,category,parent_id,sort_order FROM tags WHERE category = ? ORDER BY sort_order",
		category,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []model.Tag
	for rows.Next() {
		var t model.Tag
		if err := rows.Scan(&t.ID, &t.Name, &t.Slug, &t.Category, &t.ParentID, &t.SortOrder); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, rows.Err()
}

func (r *TagRepository) FindChildren(parentID int64) ([]model.Tag, error) {
	rows, err := r.db.Query(
		"SELECT id,name,slug,category,parent_id,sort_order FROM tags WHERE parent_id = ? ORDER BY sort_order",
		parentID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []model.Tag
	for rows.Next() {
		var t model.Tag
		if err := rows.Scan(&t.ID, &t.Name, &t.Slug, &t.Category, &t.ParentID, &t.SortOrder); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, rows.Err()
}

func (r *TagRepository) Create(req *model.TagCreateRequest) (int64, error) {
	res, err := r.db.Exec(
		"INSERT INTO tags (name,slug,category,parent_id) VALUES (?,?,?,?)",
		req.Name, req.Slug, req.Category, req.ParentID,
	)
	if err != nil {
		return 0, fmt.Errorf("Create tag error: %w", err)
	}
	return res.LastInsertId()
}
