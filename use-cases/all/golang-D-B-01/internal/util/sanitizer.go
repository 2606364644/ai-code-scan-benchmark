package util

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	reControlChars = regexp.MustCompile(`[\x00-\x1f\x7f]`)
	reMultiSpace   = regexp.MustCompile(`\s{2,}`)
	reSQLKeywords  = regexp.MustCompile(`(?i)\b(select|insert|update|delete|drop|union|exec|xp_)\b`)
)

func SanitizeString(input string) string {
	if input == "" {
		return ""
	}
	result := reControlChars.ReplaceAllString(input, "")
	result = strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return -1
	}, result)
	result = reMultiSpace.ReplaceAllString(result, " ")
	return strings.TrimSpace(result)
}

func SanitizeCacheKey(key string) string {
	if key == "" {
		return ""
	}
	var sb strings.Builder
	for _, r := range key {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' || r == '.' || r == ':' {
			sb.WriteRune(r)
		}
	}
	result := sb.String()
	if len(result) > 256 {
		result = result[:256]
	}
	return result
}

func SanitizeTagList(tags []string) []string {
	if len(tags) == 0 {
		return nil
	}
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		clean := SanitizeString(t)
		if clean != "" && len(clean) <= 64 {
			out = append(out, clean)
		}
	}
	return out
}

func ContainsSQLKeywords(input string) bool {
	return reSQLKeywords.MatchString(input)
}

func TruncateString(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen])
}
