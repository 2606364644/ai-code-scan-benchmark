package model

type Route struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Path        string            `json:"path"`
	Method      string            `json:"method"`
	TargetURL   string            `json:"target_url"`
	Headers     map[string]string `json:"headers"`
	Enabled     bool              `json:"enabled"`
}

type RouteConfig struct {
	Routes         []Route `json:"routes"`
	DefaultTimeout int     `json:"default_timeout"`
	MaxRetries     int     `json:"max_retries"`
}
