package service

import (
	"alertinjection03/internal/dispatcher"
	"alertinjection03/internal/model"
)

type AlertService struct {
	dispatcher *dispatcher.AlertDispatcher
}

func NewAlertService() *AlertService {
	return &AlertService{
		dispatcher: dispatcher.NewAlertDispatcher(),
	}
}

func (s *AlertService) TriggerAlert(req *model.AlertRequest) (*model.AlertResponse, error) {
	output, err := s.dispatcher.Dispatch(req)
	if err != nil {
		return &model.AlertResponse{
			Success:   false,
			AlertType: req.AlertType,
			Message:   req.Message,
			Error:     err.Error(),
		}, nil
	}
	return &model.AlertResponse{
		Success:   true,
		AlertType: req.AlertType,
		Message:   req.Message,
		Output:    output,
	}, nil
}
