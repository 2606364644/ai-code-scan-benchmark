package service

import (
	"errors"

	"inventory06/internal/engine"
	"inventory06/internal/model"
	"inventory06/internal/util"
)

type InventoryService struct {
	engine *engine.QueryEngine
}

func NewInventoryService(qe *engine.QueryEngine) *InventoryService {
	return &InventoryService{engine: qe}
}

func (s *InventoryService) Invoke(req *model.InvokeRequest) (*model.InvokeResponse, error) {
	if !util.ValidateValueNoSpace(req.Value) {
		return nil, errors.New("invalid value: contains spaces")
	}
	results, err := s.engine.Invoke(req.Module, req.Method, req.Value)
	if err != nil {
		return nil, err
	}
	return &model.InvokeResponse{
		Module:  req.Module,
		Method:  req.Method,
		Results: results,
	}, nil
}