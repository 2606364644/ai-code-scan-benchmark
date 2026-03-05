package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/example/golang-D-1/internal/app/model"
	"github.com/example/golang-D-1/internal/app/repository"
	"github.com/example/golang-D-1/internal/app/util"
)

type WebhookService struct {
	webhookRepo  *repository.WebhookRepository
	deliveryRepo *repository.WebhookDeliveryRepository
	httpClient   *http.Client
}

func NewWebhookService(webhookRepo *repository.WebhookRepository, deliveryRepo *repository.WebhookDeliveryRepository) *WebhookService {
	return &WebhookService{
		webhookRepo:  webhookRepo,
		deliveryRepo: deliveryRepo,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

func (s *WebhookService) CreateWebhook(req *model.CreateWebhookRequest) (*model.WebhookConfig, error) {
	ok, reason := util.ValidateWebhookURL(req.TargetURL)
	if !ok {
		return nil, fmt.Errorf("目标 URL 不合法: %s", reason)
	}

	for _, et := range req.EventTypes {
		if !util.IsAllowedEventType(et) {
			return nil, fmt.Errorf("不支持的事件类型: %s", et)
		}
	}

	cfg := &model.WebhookConfig{
		TenantID:       util.SanitizeTenantID(req.TenantID),
		Name:           strings.TrimSpace(req.Name),
		TargetURL:      util.NormalizeWebhookURL(req.TargetURL),
		EventTypes:     strings.Join(req.EventTypes, ","),
		SecretToken:    req.SecretToken,
		Status:         model.WebhookStatusActive,
		RetryCount:     util.ClampRetryCount(req.RetryCount),
		TimeoutSeconds: util.ClampTimeout(req.TimeoutSeconds),
	}

	if err := s.webhookRepo.Create(cfg); err != nil {
		return nil, fmt.Errorf("创建 Webhook 失败: %w", err)
	}
	return cfg, nil
}

func (s *WebhookService) GetWebhook(id uint) (*model.WebhookConfig, error) {
	return s.webhookRepo.FindByID(id)
}

func (s *WebhookService) ListWebhooks(tenantID string) ([]model.WebhookConfig, error) {
	return s.webhookRepo.FindByTenantID(tenantID)
}

func (s *WebhookService) UpdateWebhook(id uint, req *model.UpdateWebhookRequest) (*model.WebhookConfig, error) {
	cfg, err := s.webhookRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.TargetURL != "" {
		ok, reason := util.ValidateWebhookURL(req.TargetURL)
		if !ok {
			return nil, fmt.Errorf("目标 URL 不合法: %s", reason)
		}
		cfg.TargetURL = util.NormalizeWebhookURL(req.TargetURL)
	}

	if len(req.EventTypes) > 0 {
		for _, et := range req.EventTypes {
			if !util.IsAllowedEventType(et) {
				return nil, fmt.Errorf("不支持的事件类型: %s", et)
			}
		}
		cfg.EventTypes = strings.Join(req.EventTypes, ",")
	}

	if req.Name != "" {
		cfg.Name = strings.TrimSpace(req.Name)
	}
	if req.SecretToken != "" {
		cfg.SecretToken = req.SecretToken
	}
	if req.RetryCount > 0 {
		cfg.RetryCount = util.ClampRetryCount(req.RetryCount)
	}
	if req.TimeoutSeconds > 0 {
		cfg.TimeoutSeconds = util.ClampTimeout(req.TimeoutSeconds)
	}

	if err := s.webhookRepo.Update(cfg); err != nil {
		return nil, fmt.Errorf("更新 Webhook 失败: %w", err)
	}
	return cfg, nil
}

func (s *WebhookService) DeleteWebhook(id uint) error {
	return s.webhookRepo.Delete(id)
}

func (s *WebhookService) DispatchEvent(req *model.TriggerEventRequest) (map[string]interface{}, error) {
	if !util.IsAllowedEventType(req.EventType) {
		return nil, fmt.Errorf("不支持的事件类型: %s", req.EventType)
	}

	tenantID := util.SanitizeTenantID(req.TenantID)
	cfgs, err := s.webhookRepo.FindActiveByEventType(tenantID, req.EventType)
	if err != nil {
		return nil, fmt.Errorf("查询 Webhook 配置失败: %w", err)
	}

	payloadBytes, err := json.Marshal(map[string]interface{}{
		"event_type": req.EventType,
		"tenant_id":  tenantID,
		"payload":    req.Payload,
		"timestamp":  time.Now().Unix(),
	})
	if err != nil {
		return nil, fmt.Errorf("序列化 payload 失败: %w", err)
	}

	successCount := 0
	failedCount := 0

	for _, cfg := range cfgs {
		delivery := &model.WebhookDelivery{
			WebhookID: cfg.ID,
			TenantID:  tenantID,
			EventType: req.EventType,
			Payload:   string(payloadBytes),
			Status:    model.DeliveryStatusPending,
		}
		s.deliveryRepo.Create(delivery)

		ok, reason := util.ValidateWebhookURL(cfg.TargetURL)
		if !ok {
			delivery.Status = model.DeliveryStatusFailed
			delivery.FailReason = reason
			s.deliveryRepo.Update(delivery)
			failedCount++
			continue
		}

		statusCode, respBody, deliveryErr := s.sendRequest(cfg.TargetURL, payloadBytes, cfg.SecretToken, cfg.TimeoutSeconds)
		delivery.AttemptCount++
		delivery.StatusCode = statusCode
		delivery.ResponseBody = respBody

		if deliveryErr != nil {
			delivery.Status = model.DeliveryStatusFailed
			delivery.FailReason = deliveryErr.Error()
			failedCount++
		} else {
			now := time.Now()
			delivery.Status = model.DeliveryStatusSuccess
			delivery.DeliveredAt = &now
			successCount++
		}
		s.deliveryRepo.Update(delivery)
	}

	return map[string]interface{}{
		"total":   len(cfgs),
		"success": successCount,
		"failed":  failedCount,
	}, nil
}

func (s *WebhookService) sendRequest(targetURL string, payload []byte, secret string, timeoutSec int) (int, string, error) {
	client := &http.Client{
		Timeout:       time.Duration(timeoutSec) * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse },
	}

	httpReq, err := http.NewRequest(http.MethodPost, targetURL, bytes.NewReader(payload))
	if err != nil {
		return 0, "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	hmacHeader := util.BuildHMACHeader(payload, secret)
	if hmacHeader != "" {
		httpReq.Header.Set("X-Webhook-Signature", hmacHeader)
	}

	resp, err := client.Do(httpReq)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()

	var buf bytes.Buffer
	buf.ReadFrom(resp.Body)
	return resp.StatusCode, buf.String(), nil
}

func (s *WebhookService) GetDeliveryHistory(webhookID uint, limit, offset int) ([]model.WebhookDelivery, error) {
	return s.deliveryRepo.FindByWebhookID(webhookID, limit, offset)
}
