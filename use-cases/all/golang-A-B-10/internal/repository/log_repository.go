package repository

import (
	"database/sql"
	"fmt"

	"behaviorlog10/internal/model"
)

type LogRepository struct {
	db *sql.DB
}

func NewLogRepository(db *sql.DB) *LogRepository {
	return &LogRepository{db: db}
}

func (r *LogRepository) SearchLogs(fields string, userID int64) ([]map[string]interface{}, error) {
	query := "SELECT " + fields + " FROM behavior_logs WHERE user_id=?"
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("search query failed: %w", err)
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("failed to get columns: %w", err)
	}

	var results []map[string]interface{}
	for rows.Next() {
		vals := make([]interface{}, len(cols))
		valPtrs := make([]interface{}, len(cols))
		for i := range vals {
			valPtrs[i] = &vals[i]
		}
		if err := rows.Scan(valPtrs...); err != nil {
			return nil, err
		}
		row := make(map[string]interface{})
		for i, col := range cols {
			row[col] = vals[i]
		}
		results = append(results, row)
	}
	return results, nil
}

func (r *LogRepository) GetLogByID(id int64) (*model.BehaviorLog, error) {
	row := r.db.QueryRow(
		"SELECT id, user_id, action, resource, ip_address, user_agent, created_at FROM behavior_logs WHERE id=?",
		id,
	)
	bl := &model.BehaviorLog{}
	if err := row.Scan(&bl.ID, &bl.UserID, &bl.Action, &bl.Resource, &bl.IPAddress, &bl.UserAgent, &bl.CreatedAt); err != nil {
		return nil, fmt.Errorf("log not found: %w", err)
	}
	return bl, nil
}

func (r *LogRepository) CountByUser(userID int64) (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM behavior_logs WHERE user_id=?", userID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count query failed: %w", err)
	}
	return count, nil
}

func (r *LogRepository) GetRecentActions(userID int64, limit int) ([]model.BehaviorLog, error) {
	rows, err := r.db.Query(
		"SELECT id, user_id, action, resource, ip_address, user_agent, created_at FROM behavior_logs WHERE user_id=? ORDER BY created_at DESC LIMIT ?",
		userID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("recent query failed: %w", err)
	}
	defer rows.Close()

	var logs []model.BehaviorLog
	for rows.Next() {
		var bl model.BehaviorLog
		if err := rows.Scan(&bl.ID, &bl.UserID, &bl.Action, &bl.Resource, &bl.IPAddress, &bl.UserAgent, &bl.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, bl)
	}
	return logs, nil
}
