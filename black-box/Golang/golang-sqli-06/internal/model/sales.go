package model

// SalesData represents a sales record in the sales_records table
type SalesData struct {
	ID       uint    `gorm:"primaryKey" json:"id"`
	Category string  `json:"category"`
	Amount   float64 `json:"amount"`
	Region   string  `json:"region"`
	Status   string  `json:"status"`
}

func (SalesData) TableName() string {
	return "sales_records"
}

// SalesReportResult holds aggregation query results
type SalesReportResult struct {
	GroupCol string  `json:"group_col"`
	Total    float64 `json:"total"`
}

// SalesReportRequest represents the query parameters for the report endpoint
type SalesReportRequest struct {
	GroupBy string `form:"group_by"`
	Having  string `form:"having"`
}
