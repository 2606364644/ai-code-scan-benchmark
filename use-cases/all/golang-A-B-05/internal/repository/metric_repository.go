package repository

import (
	"database/sql"
	"fmt"

	"analytics05/internal/model"
)

type MetricRepository struct {
	db *sql.DB
}

func NewMetricRepository(db *sql.DB) *MetricRepository {
	return &MetricRepository{db: db}
}

func (r *MetricRepository) GetDefinition(name string) (*model.MetricDefinition, error) {
	var def model.MetricDefinition
	err := r.db.QueryRow(
		"SELECT name, description, unit, formula FROM metric_definitions WHERE name = ?",
		name,
	).Scan(&def.Name, &def.Description, &def.Unit, &def.Formula)
	if err != nil {
		return nil, fmt.Errorf("GetDefinition error: %w", err)
	}
	return &def, nil
}

func (r *MetricRepository) ListAll() ([]model.MetricDefinition, error) {
	rows, err := r.db.Query("SELECT name, description, unit, formula FROM metric_definitions ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var defs []model.MetricDefinition
	for rows.Next() {
		var def model.MetricDefinition
		if err := rows.Scan(&def.Name, &def.Description, &def.Unit, &def.Formula); err != nil {
			return nil, err
		}
		defs = append(defs, def)
	}
	return defs, rows.Err()
}

func (r *MetricRepository) GetConfig(metricName string) (*model.MetricConfig, error) {
	var cfg model.MetricConfig
	err := r.db.QueryRow(
		"SELECT metric_name, threshold, enabled FROM metric_configs WHERE metric_name = ?",
		metricName,
	).Scan(&cfg.MetricName, &cfg.Threshold, &cfg.Enabled)
	if err != nil {
		return nil, fmt.Errorf("GetConfig error: %w", err)
	}
	return &cfg, nil
}