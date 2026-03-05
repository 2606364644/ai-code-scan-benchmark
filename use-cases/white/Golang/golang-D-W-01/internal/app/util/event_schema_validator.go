package util

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/example/golang-D-1/internal/app/model"
)

func ValidateEventType(eventType string) error {
	if strings.TrimSpace(eventType) == "" {
		return fmt.Errorf("event_type 不能为空")
	}
	if !model.AllowedEventTypes[eventType] {
		return fmt.Errorf("不支持的事件类型: %s", eventType)
	}
	return nil
}

func ValidateTriggerDispatchRequest(req *model.TriggerDispatchRequest) error {
	if strings.TrimSpace(req.TenantID) == "" {
		return fmt.Errorf("tenant_id 不能为空")
	}
	if err := ValidateEventType(req.EventType); err != nil {
		return err
	}
	if req.Payload == nil {
		return fmt.Errorf("payload 不能为空")
	}

	payloadBytes, err := json.Marshal(req.Payload)
	if err != nil {
		return fmt.Errorf("payload 序列化失败: %v", err)
	}
	if err := ValidatePayloadSize(payloadBytes); err != nil {
		return err
	}
	return nil
}

func ValidateAndNormalizeURL(rawURL string) (string, error) {
	ok, reason := ValidateWebhookURL(rawURL)
	if !ok {
		return "", fmt.Errorf("URL 校验失败: %s", reason)
	}
	return NormalizeWebhookURL(rawURL), nil
}
