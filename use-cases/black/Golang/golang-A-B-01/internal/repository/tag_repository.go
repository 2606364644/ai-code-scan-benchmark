package repository

import (
	"database/sql"
	"crmcontact01/internal/model"
)

type TagRepository struct { db *sql.DB }

func NewTagRepository(db *sql.DB) *TagRepository { return &TagRepository{db: db} }

func (r *TagRepository) ListAll() ([]model.Tag, error) {
	rows, err := r.db.Query("SELECT id, name, color, created_at FROM tags ORDER BY name")
	if err != nil { return nil, err }
	defer rows.Close()
	var tags []model.Tag
	for rows.Next() {
		var t model.Tag
		if err := rows.Scan(&t.ID, &t.Name, &t.Color, &t.CreatedAt); err != nil { continue }
		tags = append(tags, t)
	}
	return tags, nil
}

func (r *TagRepository) AssignToContact(contactID int64, tagIDs []int64) error {
	tx, err := r.db.Begin()
	if err != nil { return err }
	defer tx.Rollback()
	_, err = tx.Exec("DELETE FROM contact_tags WHERE contact_id = ?", contactID)
	if err != nil { return err }
	for _, tagID := range tagIDs {
		_, err = tx.Exec("INSERT INTO contact_tags (contact_id, tag_id) VALUES (?, ?)", contactID, tagID)
		if err != nil { return err }
	}
	return tx.Commit()
}

func (r *TagRepository) FindByID(id int64) (*model.Tag, error) {
	var t model.Tag
	err := r.db.QueryRow("SELECT id, name, color, created_at FROM tags WHERE id = ?", id).Scan(&t.ID, &t.Name, &t.Color, &t.CreatedAt)
	if err != nil { return nil, err }
	return &t, nil
}

func (r *TagRepository) Create(req *model.TagCreateRequest) (int64, error) {
	result, err := r.db.Exec("INSERT INTO tags (name, color) VALUES (?, ?)", req.Name, req.Color)
	if err != nil { return 0, err }
	return result.LastInsertId()
}

func (r *TagRepository) Update(id int64, req *model.TagUpdateRequest) error {
	_, err := r.db.Exec("UPDATE tags SET name=?, color=? WHERE id=?", req.Name, req.Color, id)
	return err
}

func (r *TagRepository) Delete(id int64) error {
	tx, err := r.db.Begin()
	if err != nil { return err }
	defer tx.Rollback()
	_, err = tx.Exec("DELETE FROM contact_tags WHERE tag_id = ?", id)
	if err != nil { return err }
	_, err = tx.Exec("DELETE FROM tags WHERE id = ?", id)
	if err != nil { return err }
	return tx.Commit()
}

func (r *TagRepository) CountContactsByTagID(tagID int64) (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM contact_tags WHERE tag_id = ?", tagID).Scan(&count)
	return count, err
}

func (r *TagRepository) GetTagsForContact(contactID int64) ([]model.Tag, error) {
	rows, err := r.db.Query("SELECT t.id, t.name, t.color, t.created_at FROM tags t INNER JOIN contact_tags ct ON t.id = ct.tag_id WHERE ct.contact_id = ?", contactID)
	if err != nil { return nil, err }
	defer rows.Close()
	var tags []model.Tag
	for rows.Next() {
		var t model.Tag
		if err := rows.Scan(&t.ID, &t.Name, &t.Color, &t.CreatedAt); err != nil { continue }
		tags = append(tags, t)
	}
	return tags, nil
}
