package util

import (
	"regexp"
	"strings"
)

var safeValuePattern = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

func ValidateValueSafe(value string) bool {
	return safeValuePattern.MatchString(value)
}

func ValidateValueNoSpace(value string) bool {
	return !strings.Contains(value, " ")
}