package repository

import (
	"database/sql"
	"fmt"
	"time"

	"analytics05/internal/model"
)

type DashboardRepository struct {
	db *sql.DB
}

func NewDashboardRepository(db *sql.DB) *DashboardRepository {
	return &DashboardRepository{db: db}
}

func (r *DashboardRepository) GetStats() (*model.DashboardStats, error) {
	stats := &model.DashboardStats{}

	err := r.db.QueryRow(`
		SELECT
			COALESCE(SUM(amount), 0),
			COUNT(*),
			(SELECT COUNT(*) FROM users WHERE active = 1),
			COALESCE(AVG(CASE WHEN status='completed' THEN 1.0 ELSE 0.0 END), 0),
			COALESCE((SELECT region FROM orders GROUP BY region ORDER BY SUM(amount) DESC LIMIT 1), ''),
			0.0
		FROM orders
	`).Scan(
		&stats.TotalRevenue,
		&stats.TotalOrders,
		&stats.ActiveUsers,
		&stats.ConversionRate,
		&stats.TopRegion,
		&stats.GrowthRate,
	)
	if err != nil {
		return nil, fmt.Errorf("DashboardRepository.GetStats error: %w", err)
	}
	return stats, nil
}

func (r *DashboardRepository) GetTrend(metric string, days int) ([]model.TrendPoint, error) {
	var query string
	switch metric {
	case "revenue":
		query = "SELECT DATE(created_at), SUM(amount), 'revenue' FROM orders WHERE created_at >= DATE_SUB(NOW(), INTERVAL ? DAY) GROUP BY DATE(created_at) ORDER BY DATE(created_at)"
	case "orders":
		query = "SELECT DATE(created_at), COUNT(*), 'orders' FROM orders WHERE created_at >= DATE_SUB(NOW(), INTERVAL ? DAY) GROUP BY DATE(created_at) ORDER BY DATE(created_at)"
	default:
		query = "SELECT DATE(created_at), SUM(amount), 'revenue' FROM orders WHERE created_at >= DATE_SUB(NOW(), INTERVAL ? DAY) GROUP BY DATE(created_at) ORDER BY DATE(created_at)"
	}

	rows, err := r.db.Query(query, days)
	if err != nil {
		return nil, fmt.Errorf("DashboardRepository.GetTrend error: %w", err)
	}
	defer rows.Close()

	var points []model.TrendPoint
	for rows.Next() {
		var dayStr string
		var value float64
		var label string
		if err := rows.Scan(&dayStr, &value, &label); err != nil {
			return nil, err
		}
		t, _ := time.Parse("2006-01-02", dayStr)
		points = append(points, model.TrendPoint{Date: t, Value: value, Label: label})
	}
	return points, rows.Err()
}

func (r *DashboardRepository) GetKPI(period string) (*model.SalesKPI, error) {
	kpi := &model.SalesKPI{Period: period}
	err := r.db.QueryRow(
		`SELECT COALESCE(SUM(amount), 0), COUNT(*), COALESCE(AVG(amount), 0),
		 (SELECT COUNT(*) FROM users WHERE DATE_FORMAT(created_at, '%Y-%m') = ?)
		 FROM orders WHERE DATE_FORMAT(created_at, '%Y-%m') = ?`,
		period, period,
	).Scan(&kpi.Revenue, &kpi.Orders, &kpi.AvgOrder, &kpi.NewUsers)
	if err != nil {
		return nil, fmt.Errorf("DashboardRepository.GetKPI error: %w", err)
	}
	return kpi, nil
}
