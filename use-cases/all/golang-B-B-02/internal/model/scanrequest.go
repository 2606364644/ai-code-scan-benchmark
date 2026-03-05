package model

type ScanRequest struct {
	OpType     string `json:"op_type"`
	Filename   string `json:"filename"`
	ScanDepth  int    `json:"scan_depth"`
	Quarantine bool   `json:"quarantine"`
}

type ScanResponse struct {
	ScanID  string `json:"scan_id"`
	OpType  string `json:"op_type"`
	Result  string `json:"result"`
	Threats int    `json:"threats_found"`
	Error   string `json:"error,omitempty"`
}
