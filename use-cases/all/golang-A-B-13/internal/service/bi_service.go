package service

import (
	"biqueryengine13/internal/engine"
	"biqueryengine13/internal/model"
)

type BIService struct {
	engine *engine.BIEngine
}

func NewBIService(eng *engine.BIEngine) *BIService {
	return &BIService{engine: eng}
}

func (s *BIService) Invoke(req *model.InvokeRequest) (*model.InvokeResponse, error) {
	data, err := s.engine.Invoke(req.Module, req.Method, req.Value)
	if err != nil {
		return nil, err
	}
	return &model.InvokeResponse{
		Success: true,
		Module:  req.Module,
		Method:  req.Method,
		Data:    data,
	}, nil
}
