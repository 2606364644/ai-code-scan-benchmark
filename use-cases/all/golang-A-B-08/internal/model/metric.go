package model

type Metric struct {
	ID    int64   `json:"id"`
	Name  string  `json:"name"`
	Value float64 `json:"value"`
	Unit  string  `json:"unit"`
}

type ThresholdConfig struct {
	MetricName string  `json:"metric_name"`
	WarnLevel  float64 `json:"warn_level"`
	CritLevel  float64 `json:"crit_level"`
	Enabled    bool    `json:"enabled"`
}