package util

import (
	"fmt"
	"strings"
	"time"
)

func FormatTimestamp(t time.Time) string {
	return t.Format("2006-01-02 15:04:05")
}

func BuildPaginationMeta(total int64, page, pageSize int) map[string]interface{} {
	totalPages := int(total) / pageSize
	if int(total)%pageSize != 0 {
		totalPages++
	}
	return map[string]interface{}{
		"total":       total,
		"page":        page,
		"page_size":   pageSize,
		"total_pages": totalPages,
	}
}

func FormatPermissionKey(resource, action string) string {
	return fmt.Sprintf("%s:%s", strings.ToLower(resource), strings.ToLower(action))
}

func MaskSensitiveValue(val string) string {
	if len(val) <= 4 {
		return "****"
	}
	return val[:2] + strings.Repeat("*", len(val)-4) + val[len(val)-2:]
}
