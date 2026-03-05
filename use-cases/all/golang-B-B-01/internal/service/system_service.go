package service

import (
	"commandinjection01/internal/model"
	"commandinjection01/internal/util"
	"fmt"
	"net"
	"runtime"
	"strings"
	"time"
)

type SystemService struct {
	executor *util.CommandExecutor
}

func NewSystemService() *SystemService {
	return &SystemService{
		executor: util.NewCommandExecutor(),
	}
}

func (s *SystemService) PingHost(req *model.PingRequest) (*model.CommandResponse, error) {

	count := req.Count
	if count == 0 {
		count = 4
	}

	timeout := req.Timeout
	if timeout == 0 {
		timeout = 10
	}

	var command string
	if runtime.GOOS == "windows" {

		command = fmt.Sprintf("ping -n %d %s", count, req.Host)
	} else {

		command = fmt.Sprintf("ping -c %d %s", count, req.Host)
	}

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

func (s *SystemService) RunDiagnostic(req *model.DiagnosticRequest) (*model.DiagnosticResponse, error) {

	toolHandlers := map[string]func(*model.DiagnosticRequest) (*model.DiagnosticResponse, error){
		"ping":         s.handlePing,
		"port_check":   s.handlePortCheck,
		"dns_lookup":   s.handleDNSLookup,
		"latency_test": s.handleLatencyTest,
	}

	handler, exists := toolHandlers[req.Tool]
	if !exists {
		return &model.DiagnosticResponse{
			Success: false,
			Tool:    req.Tool,
			Target:  req.Target,
			Error:   fmt.Sprintf("unsupported tool: %s", req.Tool),
		}, nil
	}

	return handler(req)
}

func (s *SystemService) handlePing(req *model.DiagnosticRequest) (*model.DiagnosticResponse, error) {

	command := fmt.Sprintf("ping -c 4 %s", req.Target)

	output, err := s.executor.ExecuteWithTimeout(command, 15*time.Second)

	if err != nil {
		return &model.DiagnosticResponse{
			Success: false,
			Tool:    req.Tool,
			Target:  req.Target,
			Error:   err.Error(),
			Output:  output,
		}, nil
	}

	return &model.DiagnosticResponse{
		Success: true,
		Tool:    req.Tool,
		Target:  req.Target,
		Output:  output,
	}, nil
}

func (s *SystemService) handlePortCheck(req *model.DiagnosticRequest) (*model.DiagnosticResponse, error) {

	target := req.Target
	if !strings.Contains(target, ":") {
		target = target + ":80"
	}

	conn, err := net.DialTimeout("tcp", target, 5*time.Second)
	if err != nil {
		return &model.DiagnosticResponse{
			Success: false,
			Tool:    req.Tool,
			Target:  req.Target,
			Error:   fmt.Sprintf("port check failed: %v", err),
		}, nil
	}
	conn.Close()

	return &model.DiagnosticResponse{
		Success: true,
		Tool:    req.Tool,
		Target:  req.Target,
		Output:  fmt.Sprintf("port %s is open", target),
	}, nil
}

func (s *SystemService) handleDNSLookup(req *model.DiagnosticRequest) (*model.DiagnosticResponse, error) {

	addrs, err := net.LookupHost(req.Target)
	if err != nil {
		return &model.DiagnosticResponse{
			Success: false,
			Tool:    req.Tool,
			Target:  req.Target,
			Error:   fmt.Sprintf("dns lookup failed: %v", err),
		}, nil
	}

	return &model.DiagnosticResponse{
		Success:   true,
		Tool:      req.Tool,
		Target:    req.Target,
		Output:    fmt.Sprintf("resolved %s to %d address(es)", req.Target, len(addrs)),
		Addresses: strings.Join(addrs, ", "),
	}, nil
}

func (s *SystemService) handleLatencyTest(req *model.DiagnosticRequest) (*model.DiagnosticResponse, error) {

	target := req.Target
	if !strings.Contains(target, ":") {
		target = target + ":80"
	}

	start := time.Now()
	conn, err := net.Dial("tcp", target)
	if err != nil {
		return &model.DiagnosticResponse{
			Success: false,
			Tool:    req.Tool,
			Target:  req.Target,
			Error:   fmt.Sprintf("latency test failed: %v", err),
		}, nil
	}
	conn.Close()
	elapsed := time.Since(start)

	return &model.DiagnosticResponse{
		Success: true,
		Tool:    req.Tool,
		Target:  req.Target,
		Output:  fmt.Sprintf("connection to %s succeeded", target),
		Latency: elapsed.String(),
	}, nil
}
