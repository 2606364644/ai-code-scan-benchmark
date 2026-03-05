package model

type HealthStatus struct {
	Status    string            `json:"status"`
	Version   string            `json:"version"`
	Uptime    int64             `json:"uptime"`
	Checks    map[string]string `json:"checks"`
}

type ServiceEndpoint struct {
	Name     string `json:"name"`
	URL      string `json:"url"`
	Healthy  bool   `json:"healthy"`
	LatencyMs int64  `json:"latency_ms"`
}
