package model

// FetchRequest represents a URL fetch request
type FetchRequest struct {
	URL     string            `json:"url" binding:"required"`
	Method  string            `json:"method"`
	Headers map[string]string `json:"headers"`
	Timeout int               `json:"timeout"`
}

// BatchFetchRequest represents multiple URL fetch request
type BatchFetchRequest struct {
	URLs    []string `json:"urls" binding:"required"`
	Timeout int      `json:"timeout"`
}

// AnalyzeRequest represents website analysis request
type AnalyzeRequest struct {
	URL          string   `json:"url" binding:"required"`
	CheckLinks   bool     `json:"checkLinks"`
	CheckImages  bool     `json:"checkImages"`
	FollowRedirect bool   `json:"followRedirect"`
}

// FetchResponse represents the response from URL fetch
type FetchResponse struct {
	URL        string            `json:"url"`
	StatusCode int               `json:"statusCode"`
	Headers    map[string]string `json:"headers"`
	Body       string            `json:"body"`
	Length     int               `json:"length"`
}
