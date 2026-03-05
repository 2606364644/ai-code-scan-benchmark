package util

import "strings"

func ValidateName(name string) bool {
	return len(name) > 0 && len(name) <= 100
}

func ValidateEmail(email string) bool {
	return len(email) > 0 && strings.Contains(email, "@")
}

