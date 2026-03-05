package repository

import (
	"database/sql"
	"crmcontact01/internal/model"
)

type NotesRepository struct { db *sql.DB }

func NewNotesRepository(db *sql.DB) *NotesRepository { return &NotesRepository{db: db} }

func (r *NotesRepository) FindByContactID(contactID int64) ([]model.Note, error) {
	rows, err := r.db.Query("SELECT id, contact_id, author_id, content, note_type, created_at, updated_at FROM notes WHERE contact_id = ? ORDER BY created_at DESC", contactID)
	if err != nil { return nil, err }
	defer rows.Close()
	var notes []model.Note
	for rows.Next() {
		var n model.Note
		if err := rows.Scan(&n.ID, &n.ContactID, &n.AuthorID, &n.Content, &n.NoteType, &n.CreatedAt, &n.UpdatedAt); err != nil { continue }
		notes = append(notes, n)
	}
	return notes, nil
}

func (r *NotesRepository) FindByID(id int64) (*model.Note, error) {
	var n model.Note
	err := r.db.QueryRow("SELECT id, contact_id, author_id, content, note_type, created_at, updated_at FROM notes WHERE id = ?", id).Scan(&n.ID, &n.ContactID, &n.AuthorID, &n.Content, &n.NoteType, &n.CreatedAt, &n.UpdatedAt)
	if err != nil { return nil, err }
	return &n, nil
}

func (r *NotesRepository) Create(req *model.NoteCreateRequest, authorID int64) (int64, error) {
	noteType := req.NoteType
	if noteType == "" { noteType = "general" }
	result, err := r.db.Exec("INSERT INTO notes (contact_id, author_id, content, note_type) VALUES (?, ?, ?, ?)", req.ContactID, authorID, req.Content, noteType)
	if err != nil { return 0, err }
	return result.LastInsertId()
}

func (r *NotesRepository) Update(id int64, req *model.NoteUpdateRequest) error {
	_, err := r.db.Exec("UPDATE notes SET content=?, note_type=?, updated_at=NOW() WHERE id=?", req.Content, req.NoteType, id)
	return err
}

func (r *NotesRepository) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM notes WHERE id = ?", id)
	return err
}

func (r *NotesRepository) CountByContactID(contactID int64) (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM notes WHERE contact_id = ?", contactID).Scan(&count)
	return count, err
}
