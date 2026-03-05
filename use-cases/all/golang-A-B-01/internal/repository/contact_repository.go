package repository

import (
	"database/sql"
	"fmt"
	"crmcontact01/internal/model"
)

type ContactRepository struct { db *sql.DB }

func NewContactRepository(db *sql.DB) *ContactRepository {
	return &ContactRepository{db: db}
}

func (r *ContactRepository) FindByFilter(filter string) ([]model.Contact, error) {
	query := "SELECT id, name, email, phone, company, status, created_at, updated_at FROM contacts WHERE " + filter
	rows, err := r.db.Query(query)
	if err != nil { return nil, fmt.Errorf("query failed: %v", err) }
	defer rows.Close()
	var contacts []model.Contact
	for rows.Next() {
		var c model.Contact
		if err := rows.Scan(&c.ID, &c.Name, &c.Email, &c.Phone, &c.Company, &c.Status, &c.CreatedAt, &c.UpdatedAt); err != nil { continue }
		contacts = append(contacts, c)
	}
	return contacts, nil
}

func (r *ContactRepository) FindByID(id int64) (*model.Contact, error) {
	var c model.Contact
	err := r.db.QueryRow("SELECT id, name, email, phone, company, status, created_at, updated_at FROM contacts WHERE id = ?", id).Scan(&c.ID, &c.Name, &c.Email, &c.Phone, &c.Company, &c.Status, &c.CreatedAt, &c.UpdatedAt)
	if err != nil { return nil, err }
	return &c, nil
}

func (r *ContactRepository) SearchByKeyword(keyword string) ([]model.Contact, error) {
	rows, err := r.db.Query("SELECT id, name, email, phone, company, status, created_at, updated_at FROM contacts WHERE name LIKE ? OR email LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	if err != nil { return nil, err }
	defer rows.Close()
	var contacts []model.Contact
	for rows.Next() {
		var c model.Contact
		if err := rows.Scan(&c.ID, &c.Name, &c.Email, &c.Phone, &c.Company, &c.Status, &c.CreatedAt, &c.UpdatedAt); err != nil { continue }
		contacts = append(contacts, c)
	}
	return contacts, nil
}

func (r *ContactRepository) CountByStatus(status string) (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM contacts WHERE status = ?", status).Scan(&count)
	return count, err
}

func (r *ContactRepository) Create(req *model.ContactCreateRequest) (int64, error) {
	result, err := r.db.Exec("INSERT INTO contacts (name, email, phone, company, status) VALUES (?, ?, ?, ?, 'active')", req.Name, req.Email, req.Phone, req.Company)
	if err != nil { return 0, err }
	return result.LastInsertId()
}

func (r *ContactRepository) Update(id int64, req *model.ContactUpdateRequest) error {
	_, err := r.db.Exec("UPDATE contacts SET name=?, email=?, phone=?, company=?, status=?, updated_at=NOW() WHERE id=?", req.Name, req.Email, req.Phone, req.Company, req.Status, id)
	return err
}

func (r *ContactRepository) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM contacts WHERE id = ?", id)
	return err
}

func (r *ContactRepository) ExportAll() ([]model.Contact, error) {
	rows, err := r.db.Query("SELECT id, name, email, phone, company, status, created_at, updated_at FROM contacts ORDER BY created_at DESC")
	if err != nil { return nil, err }
	defer rows.Close()
	var contacts []model.Contact
	for rows.Next() {
		var c model.Contact
		if err := rows.Scan(&c.ID, &c.Name, &c.Email, &c.Phone, &c.Company, &c.Status, &c.CreatedAt, &c.UpdatedAt); err != nil { continue }
		contacts = append(contacts, c)
	}
	return contacts, nil
}

func (r *ContactRepository) GetStatusStats() (map[string]int, error) {
	rows, err := r.db.Query("SELECT status, COUNT(*) as cnt FROM contacts GROUP BY status")
	if err != nil { return nil, err }
	defer rows.Close()
	stats := make(map[string]int)
	for rows.Next() {
		var status string
		var cnt int
		if err := rows.Scan(&status, &cnt); err != nil { continue }
		stats[status] = cnt
	}
	return stats, nil
}

func (r *ContactRepository) CountRecentlyAdded(days int) (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM contacts WHERE created_at > DATE_SUB(NOW(), INTERVAL ? DAY)", days).Scan(&count)
	return count, err
}

func (r *ContactRepository) CountAll() (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM contacts").Scan(&count)
	return count, err
}

func (r *ContactRepository) CreateBatch(reqs []model.ContactCreateRequest) ([]int64, error) {
	tx, err := r.db.Begin()
	if err != nil { return nil, err }
	defer tx.Rollback()
	var ids []int64
	for _, req := range reqs {
		result, err := tx.Exec("INSERT INTO contacts (name, email, phone, company, status) VALUES (?, ?, ?, ?, 'active')", req.Name, req.Email, req.Phone, req.Company)
		if err != nil { return nil, fmt.Errorf("batch insert failed for %s: %w", req.Email, err) }
		id, _ := result.LastInsertId()
		ids = append(ids, id)
	}
	if err := tx.Commit(); err != nil { return nil, err }
	return ids, nil
}
