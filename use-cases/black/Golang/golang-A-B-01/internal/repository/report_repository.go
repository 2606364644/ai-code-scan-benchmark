package repository

import (
	"database/sql"
	"time"
	"crmcontact01/internal/model"
)

type ReportRepository struct { db *sql.DB }

func NewReportRepository(db *sql.DB) *ReportRepository { return &ReportRepository{db: db} }

func (r *ReportRepository) CountContactsInRange(start, end time.Time) (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM contacts WHERE created_at BETWEEN ? AND ?", start, end).Scan(&count)
	return count, err
}

func (r *ReportRepository) CountTagsInRange(start, end time.Time) (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM tags WHERE created_at BETWEEN ? AND ?", start, end).Scan(&count)
	return count, err
}

func (r *ReportRepository) GetActivitySummary(start, end time.Time) (map[string]int, error) {
	rows, err := r.db.Query("SELECT action_type, COUNT(*) as cnt FROM activity_log WHERE created_at BETWEEN ? AND ? GROUP BY action_type", start, end)
	if err != nil { return nil, err }
	defer rows.Close()
	summary := make(map[string]int)
	for rows.Next() {
		var actionType string
		var cnt int
		if err := rows.Scan(&actionType, &cnt); err != nil { continue }
		summary[actionType] = cnt
	}
	return summary, nil
}

func (r *ReportRepository) GetRecentActivity(limit int) ([]model.ActivityRecord, error) {
	rows, err := r.db.Query("SELECT id, contact_id, action_type, details, performed_by, created_at FROM activity_log ORDER BY created_at DESC LIMIT ?", limit)
	if err != nil { return nil, err }
	defer rows.Close()
	var records []model.ActivityRecord
	for rows.Next() {
		var rec model.ActivityRecord
		if err := rows.Scan(&rec.ID, &rec.ContactID, &rec.ActionType, &rec.Details, &rec.PerformedBy, &rec.CreatedAt); err != nil { continue }
		records = append(records, rec)
	}
	return records, nil
}

func (r *ReportRepository) LogActivity(contactID, userID int64, actionType, details string) error {
	_, err := r.db.Exec("INSERT INTO activity_log (contact_id, action_type, details, performed_by) VALUES (?, ?, ?, ?)", contactID, actionType, details, userID)
	return err
}

func (r *ReportRepository) GetContactsByCompany() (map[string]int, error) {
	rows, err := r.db.Query("SELECT company, COUNT(*) as cnt FROM contacts WHERE company != '' GROUP BY company ORDER BY cnt DESC LIMIT 20")
	if err != nil { return nil, err }
	defer rows.Close()
	result := make(map[string]int)
	for rows.Next() {
		var company string
		var cnt int
		if err := rows.Scan(&company, &cnt); err != nil { continue }
		result[company] = cnt
	}
	return result, nil
}
