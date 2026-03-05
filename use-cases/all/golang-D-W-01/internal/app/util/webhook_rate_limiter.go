package util

import "fmt"

const (
	minRetryInterval = 30
	maxRetryInterval = 3600
)

func ValidateRetryInterval(intervalSeconds int) int {
	if intervalSeconds < minRetryInterval {
		return minRetryInterval
	}
	if intervalSeconds > maxRetryInterval {
		return maxRetryInterval
	}
	return intervalSeconds
}

func ComputeNextRetryTime(attempt int, baseInterval int) int {
	if attempt <= 0 {
		return ValidateRetryInterval(baseInterval)
	}
	result := baseInterval
	for i := 0; i < attempt; i++ {
		result *= 2
		if result > maxRetryInterval {
			return maxRetryInterval
		}
	}
	return ValidateRetryInterval(result)
}

func IsWebhookEnabled(status string) bool {
	return status == "active"
}

func FormatDeliveryStatus(success, failed, total int) string {
	if total == 0 {
		return "无投递记录"
	}
	rate := float64(success) / float64(total) * 100
	return fmt.Sprintf("成功 %d / 失败 %d / 共 %d（成功率 %.1f%%）", success, failed, total, rate)
}
