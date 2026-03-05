package util

import (
	"fmt"
	"time"
)

var allowedLogLevels = map[string]bool{
	"debug": true,
	"info":  true,
	"warn":  true,
	"error": true,
}

func ValidateTimeRange(startTime, endTime string) error {
	if startTime == "" || endTime == "" {
		return fmt.Errorf("开始时间和结束时间不能为空")
	}

	start, err := time.Parse(time.RFC3339, startTime)
	if err != nil {
		return fmt.Errorf("开始时间格式不合法，须为 ISO8601 格式: %v", err)
	}

	end, err := time.Parse(time.RFC3339, endTime)
	if err != nil {
		return fmt.Errorf("结束时间格式不合法，须为 ISO8601 格式: %v", err)
	}

	if !start.Before(end) {
		return fmt.Errorf("开始时间必须早于结束时间")
	}
	return nil
}

func ValidateLogLevel(level string) error {
	if !allowedLogLevels[level] {
		return fmt.Errorf("不支持的日志级别: %s，允许值为 debug/info/warn/error", level)
	}
	return nil
}

func BuildDateRangeQuery(startDate, endDate string) (string, string) {
	start, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		start = time.Now().AddDate(0, 0, -7)
	}
	end, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		end = time.Now()
	}
	return start.Format(time.RFC3339), end.Add(24*time.Hour - time.Second).Format(time.RFC3339)
}

func FormatLogCount(count int64) string {
	if count < 1000 {
		return fmt.Sprintf("%d", count)
	}
	if count < 1000000 {
		return fmt.Sprintf("%.1fK", float64(count)/1000)
	}
	return fmt.Sprintf("%.1fM", float64(count)/1000000)
}
