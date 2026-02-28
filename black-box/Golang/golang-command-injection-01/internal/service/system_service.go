package service

import (
	"commandinjection01/internal/model"
	"commandinjection01/internal/util"
	"fmt"
	"runtime"
	"time"
)

// SystemService handles business logic for system operations
type SystemService struct {
	executor *util.CommandExecutor
}

// NewSystemService creates a new instance of SystemService
func NewSystemService() *SystemService {
	return &SystemService{
		executor: util.NewCommandExecutor(),
	}
}

// PingHost executes a ping command to test host connectivity
// PROPAGATION: User input flows directly into command string
func (s *SystemService) PingHost(req *model.PingRequest) (*model.CommandResponse, error) {
	// Set defaults
	count := req.Count
	if count == 0 {
		count = 4
	}

	timeout := req.Timeout
	if timeout == 0 {
		timeout = 10
	}

	// VULNERABILITY: Direct string concatenation without sanitization
	var command string
	if runtime.GOOS == "windows" {
		// Windows ping command
		// PROPAGATION: User-controlled host is directly concatenated
		command = fmt.Sprintf("ping -n %d %s", count, req.Host)
	} else {
		// Unix ping command
		// PROPAGATION: User-controlled host is directly concatenated
		command = fmt.Sprintf("ping -c %d %s", count, req.Host)
	}

	// PROPAGATION: Command string with user input flows to executor (SINK POINT)
	output, err := s.executor.ExecuteWithTimeout(command, time.Duration(timeout)*time.Second)

	response := &model.CommandResponse{
		ExecutedAt: time.Now().Format(time.RFC3339),
	}

	if err != nil {
		response.Success = false
		response.Error = err.Error()
		response.Output = output
		response.ExitCode = 1
		return response, nil
	}

	response.Success = true
	response.Output = output
	response.ExitCode = 0
	return response, nil
}
