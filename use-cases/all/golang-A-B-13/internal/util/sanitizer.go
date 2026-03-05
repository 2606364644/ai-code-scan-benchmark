package util

import (
	"html"
	"strings"
)

func SanitizeSQLFull(input string) string {
	r := strings.ReplaceAll(input, "'", "")
	r = strings.ReplaceAll(r, ";", "")
	r = strings.ReplaceAll(r, "#", "")
	return r
}

func SanitizeXSSOnly(input string) string {
	return html.EscapeString(input)
}
