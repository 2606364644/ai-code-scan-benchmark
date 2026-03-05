package util

import (
	"fmt"
	"strings"
)

func ValidateCategoryName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("分类名称不能为空")
	}
	if len(name) > 128 {
		return fmt.Errorf("分类名称超过最大长度 128")
	}
	return nil
}

func ValidateCategoryStatus(status string) bool {
	validStatuses := map[string]bool{
		"active":   true,
		"inactive": true,
	}
	return validStatuses[status]
}
