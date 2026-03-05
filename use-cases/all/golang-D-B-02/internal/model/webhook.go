package model

type WebhookEvent struct {
	EventID   string            `json:"event_id"`
	EventType string            `json:"event_type"`
	Payload   string            `json:"payload"`
	Headers   map[string]string `json:"headers"`
	Timestamp int64             `json:"timestamp"`
}

type WebhookForwardRequest struct {
	OpType     string            `json:"op_type" binding:"required"`
	WebhookURL string            `json:"webhook_url"`
	Payload    string            `json:"payload"`
	Secret     string            `json:"secret"`
	Headers    map[string]string `json:"headers"`
}

type WebhookForwardResponse struct {
	Success    bool   `json:"success"`
	OpType     string `json:"op_type"`
	StatusCode int    `json:"status_code"`
	Response   string `json:"response"`
	Message    string `json:"message"`
}
