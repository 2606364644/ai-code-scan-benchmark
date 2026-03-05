package util

import "regexp"

var allowedLogFields = map[string]bool{
	"id":         true,
	"user_id":    true,
	"action":     true,
	"resource":   true,
	"ip_address": true,
	"created_at": true,
}

func ValidateFieldsSafe(fields string) bool {
	if fields == "" {
		return false
	}
	parts := regexp.MustCompile(",").Split(fields, -1)
	for _, part := range parts {
		if !allowedLogFields[part] {
			return false
		}
	}
	return true
}

func ValidateFieldsWithAsterisk(fields string) bool {
	if fields == "" {
		return false
	}
	pat := "^[a-zA-Z0-9_,\s\*]+$"
	return regexp.MustCompile(pat).MatchString(fields)
}
