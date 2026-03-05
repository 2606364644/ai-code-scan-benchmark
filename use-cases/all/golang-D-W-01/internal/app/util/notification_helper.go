package util

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/example/golang-D-1/internal/app/model"
)

func FormatEventPayload(eventType, tenantID string, payload map[string]interface{}) ([]byte, error) {
	envelope := map[string]interface{}{
		"event_type": eventType,
		"tenant_id":  tenantID,
		"payload":    payload,
	}
	return json.Marshal(envelope)
}

func ValidatePayloadSize(payloadBytes []byte) error {
	if int64(len(payloadBytes)) > model.MaxPayloadSizeBytes {
		return fmt.Errorf("payload 超过大小限制 %d 字节", model.MaxPayloadSizeBytes)
	}
	return nil
}

func IsAllowedChannelType(channelType string) bool {
	return model.AllowedChannelTypes[strings.ToLower(channelType)]
}

func GetChannelPriority(channelType string) int {
	p, ok := model.NotificationChannelPriority[channelType]
	if !ok {
		return 99
	}
	return p
}

func BuildEventSummary(eventType, tenantID string) string {
	return fmt.Sprintf("[event_type=%s tenant=%s]", eventType, SanitizeTenantID(tenantID))
}
