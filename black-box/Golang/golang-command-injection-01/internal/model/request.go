package model

// PingRequest represents a request to ping a host
type PingRequest struct {
	// Target host to ping (IP address or domain name)
	Host string `json:"host" binding:"required"`

	// Number of ping packets to send
	Count int `json:"count"`

	// Timeout in seconds
	Timeout int `json:"timeout"`
}

// SystemInfoRequest represents a request to get system information
type SystemInfoRequest struct {
	// Type of information to retrieve (disk, memory, process, network)
	InfoType string `json:"info_type" binding:"required"`

	// Optional filter parameter
	Filter string `json:"filter"`
}

// CommandRequest represents a generic command execution request
type CommandRequest struct {
	// Command to execute
	Command string `json:"command" binding:"required"`

	// Arguments for the command
	Arguments []string `json:"arguments"`

	// Working directory
	WorkingDir string `json:"working_dir"`
}

// CommandResponse represents the response from a command execution
type CommandResponse struct {
	Success    bool   `json:"success"`
	Output     string `json:"output"`
	Error      string `json:"error,omitempty"`
	ExitCode   int    `json:"exit_code"`
	ExecutedAt string `json:"executed_at"`
}
