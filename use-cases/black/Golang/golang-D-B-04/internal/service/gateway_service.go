package service

import (
	"fmt"

	"apigateway04d/internal/engine"
	"apigateway04d/internal/model"
)

type GatewayService struct {
	engine *engine.GatewayEngine
}

func NewGatewayService(e *engine.GatewayEngine) *GatewayService {
	return &GatewayService{engine: e}
}

func (s *GatewayService) Invoke(req *model.GatewayRequest) (*model.GatewayResponse, error) {
	if req.Module == "" || req.Method == "" {
		return nil, fmt.Errorf("module and method are required")
	}
	result, err := s.engine.Invoke(req.Module, req.Method, req.Value)
	if err \!= nil {
		return nil, fmt.Errorf("invocation failed: %w", err)
	}
	return &model.GatewayResponse{
		Success: true,
		Module:  req.Module,
		Method:  req.Method,
		Result:  result,
		Message: "invocation completed",
	}, nil
}
