package util

import "strings"

func SanitizeFull(input string) string {
	r := strings.ReplaceAll(input, "'", "")
	r = strings.ReplaceAll(r, "--", "")
	r = strings.ReplaceAll(r, "/*", "")
	r = strings.ReplaceAll(r, "*/", "")
	r = strings.ReplaceAll(r, ";", "")
	r = strings.ReplaceAll(r, "#", "")
	return r
}

func SanitizeQuotesOnly(input string) string {
	return strings.ReplaceAll(input, "'", "")
}
