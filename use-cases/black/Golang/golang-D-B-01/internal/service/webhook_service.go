package service

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"cdnproxy01d/internal/model"
	"cdnproxy01d/internal/util"
)

type WebhookService struct {
	mu       sync.RWMutex
	webhooks map[string]*model.WebhookConfig
	client   *http.Client
}

func NewWebhookService() *WebhookService {
	return &WebhookService{
		webhooks: make(map[string]*model.WebhookConfig),
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (s *WebhookService) Register(req *model.WebhookRegisterRequest) (*model.WebhookConfig, error) {
	if !util.ValidateWebhookTarget(req.TargetURL) {
		return nil, fmt.Errorf("target_url must use HTTPS and be a registered partner domain")
	}
	if len(req.Events) == 0 {
		return nil, fmt.Errorf("at least one event type is required")
	}
	id := generateWebhookID()
	cfg := &model.WebhookConfig{
		ID:        id,
		Name:      req.Name,
		TargetURL: req.TargetURL,
		Events:    req.Events,
		Secret:    req.Secret,
		Headers:   req.Headers,
		Active:    true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	s.mu.Lock()
	s.webhooks[id] = cfg
	s.mu.Unlock()
	return cfg, nil
}

func (s *WebhookService) Revoke(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.webhooks[id]; !ok {
		return fmt.Errorf("webhook not found: %s", id)
	}
	delete(s.webhooks, id)
	return nil
}

func (s *WebhookService) List() []*model.WebhookConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*model.WebhookConfig, 0, len(s.webhooks))
	for _, cfg := range s.webhooks {
		out = append(out, cfg)
	}
	return out
}

func (s *WebhookService) Notify(eventType string, payload map[string]interface{}) []error {
	s.mu.RLock()
	targets := make([]*model.WebhookConfig, 0)
	for _, cfg := range s.webhooks {
		if !cfg.Active {
			continue
		}
		for _, ev := range cfg.Events {
			if ev == eventType || ev == "*" {
				targets = append(targets, cfg)
				break
			}
		}
	}
	s.mu.RUnlock()

	var errs []error
	for _, cfg := range targets {
		if err := s.deliver(cfg, eventType, payload); err != nil {
			errs = append(errs, fmt.Errorf("webhook %s: %w", cfg.ID, err))
		}
	}
	return errs
}

func (s *WebhookService) deliver(cfg *model.WebhookConfig, eventType string, payload map[string]interface{}) error {
	event := model.WebhookEvent{
		ID:         generateWebhookID(),
		WebhookID:  cfg.ID,
		EventType:  eventType,
		Payload:    payload,
		OccurredAt: time.Now(),
	}
	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}
	req, err := http.NewRequest(http.MethodPost, cfg.TargetURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Webhook-Event", eventType)
	for k, v := range cfg.Headers {
		req.Header.Set(k, v)
	}
	if cfg.Secret != "" {
		sig := computeHMAC(body, cfg.Secret)
		req.Header.Set("X-Webhook-Signature", "sha256="+sig)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("delivery failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("webhook endpoint returned %d", resp.StatusCode)
	}
	return nil
}

func computeHMAC(body []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

func generateWebhookID() string {
	return fmt.Sprintf("wh_%d", time.Now().UnixNano())
}
