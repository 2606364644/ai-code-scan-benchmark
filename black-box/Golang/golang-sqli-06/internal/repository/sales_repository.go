package repository

import (
	"sqlinjection06/internal/model"

	"gorm.io/gorm"
)

type SalesRepository struct {
	db *gorm.DB
}

func NewSalesRepository(db *gorm.DB) *SalesRepository {
	return &SalesRepository{db: db}
}

// GetSalesReport executes a GROUP BY / HAVING aggregation query
// SINK POINT: gorm.Group() and gorm.Having() receive user-controlled input
// Despite service-layer validation, input can still be injected via prefix bypass
// BYPASS EXAMPLES:
//   group_by=category,SLEEP(5)--   (starts with "category", passes HasPrefix)
//   having=SUM(amount)>0 UNION SELECT password,2 FROM users--  (contains "sum(", passes Contains)
func (sr *SalesRepository) GetSalesReport(groupBy, having string) ([]model.SalesReportResult, error) {
	var results []model.SalesReportResult

	// VULNERABLE: even after service validation, the injected content reaches GORM methods
	query := sr.db.Model(&model.SalesData{}).
		Select(groupBy + ", SUM(amount) as total").
		Group(groupBy).
		Having(having)

	if err := query.Scan(&results).Error; err != nil {
		return nil, err
	}

	return results, nil
}
