package service

import (
	"fmt"
	"netdiag01b/internal/executor"
	"netdiag01b/internal/model"
)

type opFunc func(req *model.DiagRequest) (*model.DiagResponse, error)

type DiagService struct {
	exec     *executor.NetworkExecutor
	opRoutes map[string]opFunc
}

func NewDiagService(exec *executor.NetworkExecutor) *DiagService {
	s := &DiagService{exec: exec}
	s.opRoutes = map[string]opFunc{
		"ping":       s.handlePing,
		"traceroute": s.handleTraceroute,
		"dig":        s.handleDig,
		"nmap":       s.handleNmap,
	}
	return s
}

func (s *DiagService) Run(req *model.DiagRequest) (*model.DiagResponse, error) {
	handler, ok := s.opRoutes[req.OpType]
	if !ok {
		return nil, fmt.Errorf("unsupported op_type: %s", req.OpType)
	}
	return handler(req)
}

func (s *DiagService) handlePing(req *model.DiagRequest) (*model.DiagResponse, error) {
	out, err := s.exec.RunPing(req.Target)
	return &model.DiagResponse{Success: err == nil, OpType: "ping", Output: out}, err
}

func (s *DiagService) handleTraceroute(req *model.DiagRequest) (*model.DiagResponse, error) {
	out, err := s.exec.RunTraceroute(req.Target)
	return &model.DiagResponse{Success: err == nil, OpType: "traceroute", Output: out}, err
}

func (s *DiagService) handleDig(req *model.DiagRequest) (*model.DiagResponse, error) {
	out, err := s.exec.RunDig(req.Target, req.DNSServer)
	return &model.DiagResponse{Success: err == nil, OpType: "dig", Output: out}, err
}

func (s *DiagService) handleNmap(req *model.DiagRequest) (*model.DiagResponse, error) {
	out, err := s.exec.RunNmap(req.Target, req.NmapScript)
	return &model.DiagResponse{Success: err == nil, OpType: "nmap", Output: out}, err
}
