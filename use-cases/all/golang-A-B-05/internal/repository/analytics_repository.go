package repository

import (
	"database/sql"
	"fmt"

	"analytics05/internal/model"
)

type AnalyticsRepository struct {
	db *sql.DB
}

func NewAnalyticsRepository(db *sql.DB) *AnalyticsRepository {
	return &AnalyticsRepository{db: db}
}

func (r *AnalyticsRepository) GroupBy(field string) ([]model.SummaryRow, error) {
	query := "SELECT " + field + ", SUM(amount) as total FROM orders GROUP BY " + field
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("GroupBy query error: %w", err)
	}
	defer rows.Close()

	var result []model.SummaryRow
	for rows.Next() {
		var row model.SummaryRow
		if err := rows.Scan(&row.GroupKey, &row.Total); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func (r *AnalyticsRepository) GetTotalRevenue() (float64, error) {
	var total float64
	err := r.db.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM orders").Scan(&total)
	return total, err
}

func (r *AnalyticsRepository) GetOrderCount(status string) (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM orders WHERE status = ?", status).Scan(&count)
	return count, err
}

func (r *AnalyticsRepository) GetTopProducts(limit int) ([]map[string]interface{}, error) {
	rows, err := r.db.Query(
		"SELECT product_id, SUM(amount) as total FROM orders GROUP BY product_id ORDER BY total DESC LIMIT ?",
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []map[string]interface{}
	for rows.Next() {
		var pid string
		var total float64
		if err := rows.Scan(&pid, &total); err != nil {
			return nil, err
		}
		result = append(result, map[string]interface{}{"product_id": pid, "total": total})
	}
	return result, rows.Err()
}

func (r *AnalyticsRepository) GetSalesByRegion(startDate, endDate string) ([]model.RegionRow, error) {
	rows, err := r.db.Query(
		"SELECT region, SUM(amount) as total FROM orders WHERE created_at BETWEEN ? AND ? GROUP BY region ORDER BY total DESC",
		startDate, endDate,
	)
	if err != nil {
		return nil, fmt.Errorf("GetSalesByRegion error: %w", err)
	}
	defer rows.Close()

	var result []model.RegionRow
	for rows.Next() {
		var row model.RegionRow
		if err := rows.Scan(&row.Region, &row.Total); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func (r *AnalyticsRepository) GetDailyRevenue(days int) ([]map[string]interface{}, error) {
	rows, err := r.db.Query(
		"SELECT DATE(created_at) as day, SUM(amount) as revenue FROM orders WHERE created_at >= DATE_SUB(NOW(), INTERVAL ? DAY) GROUP BY day ORDER BY day",
		days,
	)
	if err != nil {
		return nil, fmt.Errorf("GetDailyRevenue error: %w", err)
	}
	defer rows.Close()

	var result []map[string]interface{}
	for rows.Next() {
		var day string
		var revenue float64
		if err := rows.Scan(&day, &revenue); err != nil {
			return nil, err
		}
		result = append(result, map[string]interface{}{"day": day, "revenue": revenue})
	}
	return result, rows.Err()
}

func (r *AnalyticsRepository) GetSummary() (*model.AnalyticsSummary, error) {
	summary := &model.AnalyticsSummary{}
	err := r.db.QueryRow(
		"SELECT COALESCE(SUM(amount), 0), COUNT(*), COUNT(DISTINCT region) FROM orders",
	).Scan(&summary.TotalRevenue, &summary.TotalOrders, &summary.UniqueRegions)
	if err != nil {
		return nil, fmt.Errorf("GetSummary error: %w", err)
	}
	return summary, nil
}
