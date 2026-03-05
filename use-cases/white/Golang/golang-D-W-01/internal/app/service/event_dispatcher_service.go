package service

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/example/golang-D-1/internal/app/model"
	"github.com/example/golang-D-1/internal/app/repository"
	"github.com/example/golang-D-1/internal/app/util"
)

type EventHandlerFunc func(req *model.TriggerEventRequest) (map[string]interface{}, error)

type EventDispatcherService struct {
	webhookSvc   *WebhookService
	eventLogRepo *repository.EventLogRepository
}

func NewEventDispatcherService(
	webhookSvc *WebhookService,
	eventLogRepo *repository.EventLogRepository,
) *EventDispatcherService {
	return &EventDispatcherService{
		webhookSvc:   webhookSvc,
		eventLogRepo: eventLogRepo,
	}
}

func (s *EventDispatcherService) Dispatch(req *model.TriggerDispatchRequest) (map[string]interface{}, error) {

	triggerReq := &model.TriggerEventRequest{
		TenantID:  req.TenantID,
		EventType: req.EventType,
		Payload:   req.Payload,
	}
	if err := util.ValidateTriggerDispatchRequest(req); err != nil {
		return nil, err
	}

	payloadBytes, _ := json.Marshal(req.Payload)
	eventLog := &model.EventLog{
		TenantID:  util.SanitizeTenantID(req.TenantID),
		EventType: req.EventType,
		Payload:   string(payloadBytes),
		Status:    model.EventLogStatusPending,
	}
	s.eventLogRepo.Create(eventLog)

	handlers := []EventHandlerFunc{
		s.sendWebhookHandler,
		s.logEventHandler,
		s.notifySlackHandler,
	}

	var lastResult map[string]interface{}
	var lastErr error

	for _, handler := range handlers {
		result, err := handler(triggerReq)
		if err != nil {

			lastErr = err
			continue
		}
		if result != nil {
			lastResult = result
		}
	}

	now := time.Now()
	if lastErr != nil {
		eventLog.Status = model.EventLogStatusFailed
		eventLog.FailReason = lastErr.Error()
	} else {
		eventLog.Status = model.EventLogStatusDelivered
		eventLog.ProcessedAt = &now
	}
	s.eventLogRepo.Update(eventLog)

	return lastResult, nil
}

func (s *EventDispatcherService) sendWebhookHandler(req *model.TriggerEventRequest) (map[string]interface{}, error) {
	return s.webhookSvc.DispatchEvent(req)
}

func (s *EventDispatcherService) logEventHandler(req *model.TriggerEventRequest) (map[string]interface{}, error) {
	summary := util.BuildEventSummary(req.EventType, req.TenantID)
	return map[string]interface{}{"logged": true, "summary": summary}, nil
}

func (s *EventDispatcherService) notifySlackHandler(req *model.TriggerEventRequest) (map[string]interface{}, error) {

	summary := fmt.Sprintf("Event: %s, Tenant: %s", req.EventType, util.SanitizeTenantID(req.TenantID))
	return map[string]interface{}{"slack_notified": false, "message": summary}, nil
}

func (s *EventDispatcherService) GetEventLogs(tenantID string, limit, offset int) ([]model.EventLog, error) {
	return s.eventLogRepo.FindByTenantID(util.SanitizeTenantID(tenantID), limit, offset)
}
