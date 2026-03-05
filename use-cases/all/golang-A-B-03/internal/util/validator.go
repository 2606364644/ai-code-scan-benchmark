package util

import (
	"regexp"
	"strings"
)

func ValidateClauseSafe(clause string) bool {
	if len(clause) > 200 { return false }
	dangerous := []string{";", "--", "/*", "DROP", "DELETE", "INSERT", "EXEC", "UNION"}
	upper := strings.ToUpper(clause)
	for _, d := range dangerous { if strings.Contains(upper, d) { return false } }
	return true
}

func ValidateClausePartial(clause string) bool {
	if len(clause) > 200 { return false }
	dangerous := []string{"DROP", "DELETE", "INSERT", "EXEC", "UNION"}
	upper := strings.ToUpper(clause)
	for _, d := range dangerous { if strings.Contains(upper, d) { return false } }

	partialRe := regexp.MustCompile(`^[a-zA-Z0-9 =,.'.-_]+$`)
	return partialRe.MatchString(clause)
}
