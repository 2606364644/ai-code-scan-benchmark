package util

import (
	"fmt"
	"time"

	"github.com/example/golang-D-2/internal/app/model"
)

func BuildCDNAccessLog(tenantID, sourceURL, status string, sizeBytes int64) string {
	ts := time.Now().Format("2006-01-02T15:04:05Z07:00")
	return fmt.Sprintf("[%s] tenant=%s url=%s status=%s size=%s",
		ts, tenantID, sourceURL, status, FormatBandwidthBytes(sizeBytes))
}

func ParsePeriodKey(period string) string {
	now := time.Now()
	switch period {
	case model.BandwidthPeriodHourly:
		return now.Format("2006010215")
	case model.BandwidthPeriodDaily:
		return now.Format("20060102")
	case model.BandwidthPeriodMonthly:
		return now.Format("200601")
	default:
		return now.Format("20060102")
	}
}

func ValidateStatPeriod(period string) error {
	if !model.AllowedBandwidthPeriods[period] {
		return fmt.Errorf("不支持的统计周期: %s，可选值: hourly, daily, monthly", period)
	}
	return nil
}
