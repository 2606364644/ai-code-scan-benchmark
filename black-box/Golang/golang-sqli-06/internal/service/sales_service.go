package service

import (
	"errors"
	"sqlinjection06/internal/model"
	"sqlinjection06/internal/repository"
	"strings"
)

type SalesService struct {
	salesRepo *repository.SalesRepository
}

func NewSalesService(salesRepo *repository.SalesRepository) *SalesService {
	return &SalesService{salesRepo: salesRepo}
}

// isValidGroupBy checks if the group_by parameter starts with an allowed field prefix
// FLAW: HasPrefix only checks the beginning of the string
// BYPASS: "category,SLEEP(5)--" starts with "category" and passes this check
func isValidGroupBy(groupBy string) bool {
	allowedPrefixes := []string{"category", "region", "status"}
	lower := strings.ToLower(strings.TrimSpace(groupBy))
	for _, prefix := range allowedPrefixes {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}

// isValidHaving checks if the having clause contains an allowed aggregate function
// FLAW: strings.Contains only verifies presence, not full content
// BYPASS: "SUM(amount)>0 UNION SELECT password,2 FROM users--" contains "sum(" and passes
func isValidHaving(having string) bool {
	if len(having) > 100 {
		return false
	}
	lower := strings.ToLower(having)
	allowedAggregates := []string{"sum(", "count(", "avg(", "max(", "min("}
	for _, agg := range allowedAggregates {
		if strings.Contains(lower, agg) {
			return true
		}
	}
	return false
}

// GetSalesReport validates parameters with bypassable prefix checks before passing to repository
// PROPAGATION: validation appears to exist but can be bypassed via prefix matching
func (ss *SalesService) GetSalesReport(groupBy, having string) ([]model.SalesReportResult, error) {
	if groupBy == "" {
		return nil, errors.New("group_by parameter is required")
	}

	// BYPASSABLE CHECK: HasPrefix does not validate the full string
	if !isValidGroupBy(groupBy) {
		return nil, errors.New("invalid group_by field: must start with an allowed field name")
	}

	// BYPASSABLE CHECK: Contains does not ensure the expression is safe
	if having != "" && !isValidHaving(having) {
		return nil, errors.New("invalid having clause: must contain a valid aggregate function")
	}

	return ss.salesRepo.GetSalesReport(groupBy, having)
}
