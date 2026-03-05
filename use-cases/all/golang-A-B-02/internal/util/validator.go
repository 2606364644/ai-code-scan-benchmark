package util

import "strings"

func ValidateSortFieldExact(field string) bool {
	allowed := []string{"price", "name", "stock", "created_at", "price DESC", "name DESC"}
	for _, a := range allowed {
		if field == a { return true }
	}
	return false
}

func ValidateSortFieldPrefix(field string) bool {
	if len(field) > 100 { return false }

	allowed := []string{"price", "name", "stock", "created_at"}
	for _, prefix := range allowed {
		if strings.HasPrefix(field, prefix) { return true }
	}
	return false
}

func ValidateKeyword(keyword string) bool {
	return len(keyword) > 0 && len(keyword) <= 100
}
