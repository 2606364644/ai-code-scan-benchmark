package service

import (
	"sqlinjection05/internal/model"
	"sqlinjection05/internal/repository"
)

type SalesService struct {
	salesRepo *repository.SalesRepository
}

func NewSalesService(salesRepo *repository.SalesRepository) *SalesService {
	return &SalesService{salesRepo: salesRepo}
}

// GetSalesReport passes group_by and having directly to repository without any protection
// PROPAGATION: no filtering or validation applied
func (ss *SalesService) GetSalesReport(groupBy, having string) ([]model.SalesReportResult, error) {
	// NO PROTECTION - parameters are passed directly to repository
	return ss.salesRepo.GetSalesReport(groupBy, having)
}
