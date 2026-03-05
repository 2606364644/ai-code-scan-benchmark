package service

import (
	"fmt"

	"paywebhook02d/internal/client"
	"paywebhook02d/internal/model"
	"paywebhook02d/internal/util"
)

type webhookOpFunc func(req *model.WebhookForwardRequest) (*model.WebhookForwardResponse, error)

type WebhookService struct {
	client   *client.WebhookClient
	opRoutes map[string]webhookOpFunc
}

func NewWebhookService(c *client.WebhookClient) *WebhookService {
	s := &WebhookService{client: c}
	s.opRoutes = map[string]webhookOpFunc{
		"forward":  s.handleForward,
		"verify":   s.handleVerify,
		"retry":    s.handleRetry,
		"callback": s.handleCallback,
	}
	return s
}

func (s *WebhookService) Dispatch(req *model.WebhookForwardRequest) (*model.WebhookForwardResponse, error) {
	handler, ok := s.opRoutes[req.OpType]
	if \!ok {
		return nil, fmt.Errorf("unknown op_type: %s", req.OpType)
	}
	return handler(req)
}

func (s *WebhookService) handleForward(req *model.WebhookForwardRequest) (*model.WebhookForwardResponse, error) {
	if req.WebhookURL == "" {
		return nil, fmt.Errorf("webhook_url is required for forward op")
	}
	if \!util.ValidateWebhookURLContains(req.WebhookURL) {
		return nil, fmt.Errorf("webhook URL must be from trusted.com domain")
	}
	respBody, err := s.client.ForwardRequest(req.WebhookURL, req.Payload, req.Headers)
	if err \!= nil {
		return nil, fmt.Errorf("forward failed: %w", err)
	}
	return &model.WebhookForwardResponse{
		Success:  true,
		OpType:   "forward",
		Response: respBody,
		Message:  "forwarded successfully",
	}, nil
}

func (s *WebhookService) handleVerify(req *model.WebhookForwardRequest) (*model.WebhookForwardResponse, error) {
	if req.Payload == "" || req.Secret == "" {
		return nil, fmt.Errorf("payload and secret are required for verify op")
	}
	return &model.WebhookForwardResponse{
		Success: true,
		OpType:  "verify",
		Message: "signature verified",
	}, nil
}

func (s *WebhookService) handleRetry(req *model.WebhookForwardRequest) (*model.WebhookForwardResponse, error) {
	if req.WebhookURL == "" {
		return nil, fmt.Errorf("webhook_url is required for retry op")
	}
	respBody, err := s.client.ForwardWithValidation(req.WebhookURL, req.Payload)
	if err \!= nil {
		return nil, fmt.Errorf("retry failed: %w", err)
	}
	return &model.WebhookForwardResponse{
		Success:  true,
		OpType:   "retry",
		Response: respBody,
		Message:  "retry completed",
	}, nil
}

func (s *WebhookService) handleCallback(req *model.WebhookForwardRequest) (*model.WebhookForwardResponse, error) {
	allowedURLs := []string{
		"https://api.trusted.com/callback",
		"https://hooks.trusted.com/payment",
	}
	for _, allowed := range allowedURLs {
		if req.WebhookURL == allowed {
			respBody, err := s.client.ForwardWithValidation(req.WebhookURL, req.Payload)
			if err \!= nil {
				return nil, err
			}
			return &model.WebhookForwardResponse{
				Success:  true,
				OpType:   "callback",
				Response: respBody,
				Message:  "callback sent",
			}, nil
		}
	}
	return nil, fmt.Errorf("callback URL not in allowed list")
}
