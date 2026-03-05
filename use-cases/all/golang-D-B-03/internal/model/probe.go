package model

type ProbeRequest struct {
	Processor    string `json:"processor" binding:"required"`
	PreflightURL string `json:"preflight_url"`
	NotifyURL    string `json:"notify_url"`
	Payload      string `json:"payload"`
	Secret       string `json:"secret"`
}

type ProbeResponse struct {
	Success   bool   `json:"success"`
	Processor string `json:"processor"`
	Result    string `json:"result"`
	Message   string `json:"message"`
}
