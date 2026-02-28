package model

// ProxyRequest represents a request to proxy an HTTP call
type ProxyRequest struct {
	// Target URL to proxy the request to
	TargetURL string `json:"target_url" binding:"required"`

	// HTTP method to use (GET, POST, etc.)
	Method string `json:"method" binding:"required"`

	// Request body for POST/PUT requests
	Body string `json:"body"`

	// Custom headers to include
	Headers map[string]string `json:"headers"`

	// Timeout in seconds
	Timeout int `json:"timeout"`
}

// ProxyResponse represents the response from a proxied request
type ProxyResponse struct {
	StatusCode int               `json:"status_code"`
	Body       string            `json:"body"`
	Headers    map[string]string `json:"headers"`
	Success    bool              `json:"success"`
	Error      string            `json:"error,omitempty"`
}
