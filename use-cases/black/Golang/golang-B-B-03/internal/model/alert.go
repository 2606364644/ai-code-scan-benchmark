package model

type AlertRequest struct {
	AlertType  string `json:"alert_type" binding:"required"`
	Message    string `json:"message"`
	Severity   string `json:"severity"`
	ScriptPath string `json:"script_path"`
	ScriptArgs string `json:"script_args"`
	WebhookURL string `json:"webhook_url"`
	Recipients string `json:"recipients"`
}

type AlertResponse struct {
	Success   bool   `json:"success"`
	AlertType string `json:"alert_type"`
	Message   string `json:"message"`
	Output    string `json:"output,omitempty"`
	Error     string `json:"error,omitempty"`
}
