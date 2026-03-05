package util

import (
	"regexp"
	"strings"
)

var allowedTables = map[string]bool{
	"transactions": true,
	"accounts":     true,
	"ledger":       true,
	"audit_log":    true,
}

func ValidateTableNameSafe(name string) bool {
	return allowedTables[name]
}

func ValidateTableNamePrefix(name string) bool {
	knownPrefixes := []string{"transactions", "accounts", "ledger", "audit_log"}
	for _, prefix := range knownPrefixes {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

var usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_]{3,32}$`)

func ValidateUsername(username string) bool {
	return usernameRegex.MatchString(username)
}

func ValidateCurrency(currency string) bool {
	allowed := map[string]bool{"CNY": true, "USD": true, "EUR": true, "JPY": true, "GBP": true}
	return allowed[strings.ToUpper(currency)]
}

func ValidateDateFormat(date string) bool {
	matched, _ := regexp.MatchString(`^\d{4}-\d{2}-\d{2}$`, date)
	return matched
}
