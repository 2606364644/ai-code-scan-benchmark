package model

import "time"

const (
	BandwidthPeriodHourly  = "hourly"
	BandwidthPeriodDaily   = "daily"
	BandwidthPeriodMonthly = "monthly"
)

var AllowedBandwidthPeriods = map[string]bool{
	BandwidthPeriodHourly:  true,
	BandwidthPeriodDaily:   true,
	BandwidthPeriodMonthly: true,
}

type BandwidthStat struct {
	ID            uint      `gorm:"primarykey" json:"id"`
	TenantID      string    `gorm:"size:64;not null;index" json:"tenant_id"`
	Period        string    `gorm:"size:32;not null" json:"period"`
	PeriodStart   time.Time `gorm:"not null" json:"period_start"`
	BytesIn       int64     `gorm:"default:0" json:"bytes_in"`
	BytesOut      int64     `gorm:"default:0" json:"bytes_out"`
	RequestCount  int64     `gorm:"default:0" json:"request_count"`
	CacheHitCount int64     `gorm:"default:0" json:"cache_hit_count"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
