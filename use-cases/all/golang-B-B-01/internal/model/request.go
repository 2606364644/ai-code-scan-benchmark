package model

type DiagRequest struct {
	OpType     string `json:"op_type"`
	Target     string `json:"target"`
	NmapScript string `json:"nmap_script"`
	Interface  string `json:"interface"`
	DNSServer  string `json:"dns_server"`
}

type DiagResponse struct {
	Success bool   `json:"success"`
	OpType  string `json:"op_type"`
	Output  string `json:"output"`
	Error   string `json:"error,omitempty"`
}
