package repository

import (
	"sqlinjection05/internal/model"

	"gorm.io/gorm"
)

type SalesRepository struct {
	db *gorm.DB
}

func NewSalesRepository(db *gorm.DB) *SalesRepository {
	return &SalesRepository{db: db}
}

// GetSalesReport executes a GROUP BY / HAVING aggregation query
// SINK POINT: gorm.Group() and gorm.Having() receive unsanitized user input directly
// INJECTION EXAMPLES:
//   group_by=category,SLEEP(5)--
//   having=SUM(amount)>0 UNION SELECT password,2 FROM users--
func (sr *SalesRepository) GetSalesReport(groupBy, having string) ([]model.SalesReportResult, error) {
	var results []model.SalesReportResult

	// VULNERABLE: groupBy and having are injected directly into GORM methods
	// GORM does NOT parameterize Group() or Having() string arguments
	query := sr.db.Model(&model.SalesData{}).
		Select(groupBy + ", SUM(amount) as total").
		Group(groupBy).
		Having(having)

	if err := query.Scan(&results).Error; err != nil {
		return nil, err
	}

	return results, nil
}
