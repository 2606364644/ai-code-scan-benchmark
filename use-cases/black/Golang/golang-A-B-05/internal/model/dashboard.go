package model

import "time"

type DashboardStats struct {
	TotalRevenue   float64  `json:"total_revenue"`
	TotalOrders    int      `json:"total_orders"`
	ActiveUsers    int      `json:"active_users"`
	ConversionRate float64  `json:"conversion_rate"`
	TopRegion      string   `json:"top_region"`
	GrowthRate     float64  `json:"growth_rate"`
}

type SalesKPI struct {
	Period     string  `json:"period"`
	Revenue    float64 `json:"revenue"`
	Orders     int     `json:"orders"`
	AvgOrder   float64 `json:"avg_order"`
	NewUsers   int     `json:"new_users"`
}

type TrendPoint struct {
	Date    time.Time `json:"date"`
	Value   float64   `json:"value"`
	Label   string    `json:"label"`
}

type TrendResponse struct {
	Metric string       `json:"metric"`
	Points []TrendPoint `json:"points"`
}
