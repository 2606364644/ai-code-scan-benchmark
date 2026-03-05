package util

import (
	"regexp"
	"strings"
)

var (
	allowedActions = map[string]bool{
		"filter_by_type":  true,
		"count_by_type":   true,
		"list_by_role":    true,
		"list_by_tenant":  true,
	}
	validIdentifierRe = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)
)

func IsAllowedAction(action string) bool {
	return allowedActions[action]
}

func IsValidIdentifier(s string) bool {
	return validIdentifierRe.MatchString(s)
}

func IsValidPageSize(size int) bool {
	return size > 0 && size <= 200
}

func NormalizeAction(action string) string {
	return strings.ToLower(strings.TrimSpace(action))
}

func TruncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen]
}
