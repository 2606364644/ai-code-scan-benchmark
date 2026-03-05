package model

type MetricDefinition struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Unit        string `json:"unit"`
	Formula     string `json:"formula"`
}

type MetricConfig struct {
	MetricName string  `json:"metric_name"`
	Threshold  float64 `json:"threshold"`
	Enabled    bool    `json:"enabled"`
}