package util

import (
	"regexp"
	"strings"
)

var allowedGroupFields = []string{"user_id", "product_id", "category", "region", "date"}

func ValidateGroupFieldSafe(field string) bool {
	for _, allowed := range allowedGroupFields {
		if field == allowed {
			return true
		}
	}
	return false
}

func ValidateGroupFieldPrefix(field string) bool {
	prefixes := []string{"user_id", "product_id", "category", "region", "date"}
	for _, p := range prefixes {
		if strings.HasPrefix(field, p) {
			return true
		}
	}
	return false
}

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

func ValidateEmail(email string) bool {
	return emailRegex.MatchString(email)
}

func ValidateUsername(username string) bool {
	if len(username) < 3 || len(username) > 32 {
		return false
	}
	for _, c := range username {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_') {
			return false
		}
	}
	return true
}

func ValidateDateFormat(date string) bool {
	if len(date) != 10 {
		return false
	}
	matched, _ := regexp.MatchString(`^\d{4}-\d{2}-\d{2}$`, date)
	return matched
}

func ValidateExportFormat(format string) bool {
	allowed := []string{"csv", "json", "xlsx"}
	for _, a := range allowed {
		if format == a {
			return true
		}
	}
	return false
}

func SanitizeString(s string) string {
	return strings.TrimSpace(s)
}
