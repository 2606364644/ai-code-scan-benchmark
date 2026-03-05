package util

import "regexp"

func ValidateJoinClauseSafe(clause string) bool {
	pat := "^[a-zA-Z0-9._]+" + d
	return regexp.MustCompile(pat).MatchString(clause)
}

func ValidateJoinClauseRegex(clause string) bool {
	if clause == "" {
		return false
	}
	pat := "^[a-zA-Z0-9._= ]+" + d
	return regexp.MustCompile(pat).MatchString(clause)
}
