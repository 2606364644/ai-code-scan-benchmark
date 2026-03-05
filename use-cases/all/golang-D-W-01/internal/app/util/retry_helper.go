package util

import (
	"fmt"
	"time"
)

type RetryConfig struct {
	MaxAttempts int
	BaseDelay   time.Duration
	MaxDelay    time.Duration
}

var DefaultRetryConfig = RetryConfig{
	MaxAttempts: 3,
	BaseDelay:   1 * time.Second,
	MaxDelay:    30 * time.Second,
}

func ComputeBackoffDelay(attempt int, cfg RetryConfig) time.Duration {
	if attempt <= 0 {
		return cfg.BaseDelay
	}
	delay := cfg.BaseDelay
	for i := 0; i < attempt; i++ {
		delay *= 2
		if delay > cfg.MaxDelay {
			delay = cfg.MaxDelay
			break
		}
	}
	return delay
}

func ShouldRetry(attempt, maxAttempts int, statusCode int) bool {
	if attempt >= maxAttempts {
		return false
	}

	return statusCode >= 500 || statusCode == 0
}

func FormatRetryInfo(attempt, maxAttempts int, lastStatusCode int) string {
	return fmt.Sprintf("第 %d/%d 次尝试，上次状态码: %d", attempt, maxAttempts, lastStatusCode)
}
