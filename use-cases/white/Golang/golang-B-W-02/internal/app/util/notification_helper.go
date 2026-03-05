package util

import (
	"fmt"
	"strings"
	"time"

	"github.com/example/golang-rce-2/internal/app/model"
)

func ValidateNotifyType(notifyType string) error {
	if !model.AllowedNotifyTypes[notifyType] {
		return fmt.Errorf("不支持的通知类型: %s", notifyType)
	}
	return nil
}

func FormatNotifyTarget(notifyType, target string) string {
	switch notifyType {
	case model.NotifyTypeEmail:
		return strings.ToLower(strings.TrimSpace(target))
	case model.NotifyTypeWebhook, model.NotifyTypeSlack:
		return strings.TrimSpace(target)
	default:
		return target
	}
}

func SanitizeNotifyTarget(target string) string {
	var sb strings.Builder
	for _, ch := range target {
		if ch >= 0x20 && ch != 0x7f {
			sb.WriteRune(ch)
		}
	}
	return strings.TrimSpace(sb.String())
}

func BuildNotifyPayload(event, tenantID, detail string) map[string]interface{} {
	return map[string]interface{}{
		"event":     event,
		"tenant_id": tenantID,
		"detail":    detail,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	}
}
