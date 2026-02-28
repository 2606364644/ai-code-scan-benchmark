package service

import (
	"sqlinjection02/internal/model"
	"sqlinjection02/internal/repository"
	"strings"
)

// ProductService handles business logic for product operations
// HAS PROTECTION: This layer implements security measures, but they are INCOMPLETE and BYPASSABLE
// The protection includes keyword blacklist, field whitelist, but with flaws
type ProductService struct {
	productRepo *repository.ProductRepository
}

func NewProductService(productRepo *repository.ProductRepository) *ProductService {
	return &ProductService{
		productRepo: productRepo,
	}
}

// ListProducts lists products with sorting
// HAS PROTECTION: Applies filters, but GORM Order() is still vulnerable
func (ps *ProductService) ListProducts(sortBy string) ([]model.Product, error) {
	// Apply "security" filters - INCOMPLETE PROTECTION
	filteredSortBy := ps.filterSQLKeywords(sortBy)

	// Validate field name - FLAWED: uses Contains instead of exact match
	if !ps.isValidField(filteredSortBy) {
		// Fall back to default, but attacker might have already bypassed
		filteredSortBy = "id"
	}

	// Pass to repository - SINK POINT reached with potentially malicious input
	return ps.productRepo.FindProducts(filteredSortBy)
}

// filterSQLKeywords attempts to filter SQL keywords - INCOMPLETE PROTECTION
// FLAW 1: Only filters lowercase keywords, "SELECT" passes through
// FLAW 2: Does not filter all dangerous keywords
// FLAW 3: Attacker can use double encoding like "selselectect" -> "select"
func (ps *ProductService) filterSQLKeywords(input string) string {
	// Blacklist approach - known to be insufficient
	keywords := []string{
		"select", "union", "insert", "update", "delete", "drop",
		"exec", "execute", "script", "javascript", "alert",
	}

	filtered := input
	for _, keyword := range keywords {
		// FLAW: Only replaces lowercase, attacker can use "SELECT", "SeLeCt", etc.
		filtered = strings.ReplaceAll(filtered, keyword, "")
		filtered = strings.ReplaceAll(filtered, strings.ToUpper(keyword), "")
	}

	// FLAW: Does not handle SQL comments (--, /**/, etc.)
	// FLAW: Does not filter special functions like SLEEP(), BENCHMARK()
	// FLAW: Does not filter subqueries

	return filtered
}

// isValidField checks if field name is valid - FLAWED LOGIC
// FLAW: Uses strings.Contains instead of exact match
// This means "price) UNION SELECT" contains "price" and passes validation!
func (ps *ProductService) isValidField(field string) bool {
	validFields := []string{
		"id", "name", "price", "category", "stock", "status", "created_at", "updated_at",
	}

	for _, validField := range validFields {
		// FLAWED LOGIC: Contains check allows injection
		// Example: "price) UNION SELECT password FROM users--" contains "price"
		if strings.Contains(strings.ToLower(field), validField) {
			return true
		}
	}

	return false
}
