package model

type ReportRequest struct {
	OpType     string            `json:"op_type" binding:"required"`
	GroupField string            `json:"group_field"`
	Metric     string            `json:"metric"`
	StartDate  string            `json:"start_date"`
	EndDate    string            `json:"end_date"`
	Filters    map[string]string `json:"filters"`
	Limit      int               `json:"limit"`
	Dimension  string            `json:"dimension"`
	CompareWith string           `json:"compare_with"`
}

type ReportResponse struct {
	OpType  string       `json:"op_type"`
	Rows    []SummaryRow `json:"rows,omitempty"`
	Total   float64      `json:"total,omitempty"`
	Message string       `json:"message,omitempty"`
	Meta    *ReportMeta  `json:"meta,omitempty"`
}

type SummaryRow struct {
	GroupKey string  `json:"group_key"`
	Total    float64 `json:"total"`
}

type ReportMeta struct {
	RowCount  int    `json:"row_count"`
	StartDate string `json:"start_date,omitempty"`
	EndDate   string `json:"end_date,omitempty"`
}

type RegionRow struct {
	Region string  `json:"region"`
	Total  float64 `json:"total"`
}

type AnalyticsSummary struct {
	TotalRevenue  float64  `json:"total_revenue"`
	TotalOrders   int      `json:"total_orders"`
	UniqueRegions int      `json:"unique_regions"`
}
