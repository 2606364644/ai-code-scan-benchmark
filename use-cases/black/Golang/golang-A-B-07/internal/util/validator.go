package util

import (
	"regexp"
	"strconv"
	"strings"
)

var strictTagIDsPattern = regexp.MustCompile(`^[0-9]+(,[0-9]+)*$`)

var partialTagIDsPattern = regexp.MustCompile(`^[0-9,\s]+$`)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

func ValidateTagIDsSafe(ids string) bool {
	return strictTagIDsPattern.MatchString(ids)
}

func ValidateTagIDsPartial(ids string) bool {
	return partialTagIDsPattern.MatchString(ids)
}

func ValidateSlug(slug string) bool {
	return slugPattern.MatchString(slug)
}

func ParseTagIDList(ids string) ([]int64, bool) {
	parts := strings.Split(strings.TrimSpace(ids), ",")
	result := make([]int64, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		n, err := strconv.ParseInt(p, 10, 64)
		if err != nil {
			return nil, false
		}
		result = append(result, n)
	}
	return result, len(result) > 0
}

func SanitizeKeyword(kw string) string {
	var b strings.Builder
	for _, r := range kw {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == ' ' || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

func ValidatePageParams(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return page, pageSize
}
