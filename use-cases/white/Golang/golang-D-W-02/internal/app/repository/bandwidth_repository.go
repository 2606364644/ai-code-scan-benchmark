package repository

import (
	"fmt"
	"time"

	"github.com/example/golang-D-2/internal/app/model"
	"gorm.io/gorm"
)

type BandwidthStatRepository struct {
	db *gorm.DB
}

func NewBandwidthStatRepository(db *gorm.DB) *BandwidthStatRepository {
	return &BandwidthStatRepository{db: db}
}

func (r *BandwidthStatRepository) Upsert(stat *model.BandwidthStat) error {
	var existing model.BandwidthStat
	err := r.db.Where("tenant_id = ? AND period = ? AND period_start = ?",
		stat.TenantID, stat.Period, stat.PeriodStart).First(&existing).Error
	if err != nil {
		return r.db.Create(stat).Error
	}
	existing.BytesIn += stat.BytesIn
	existing.BytesOut += stat.BytesOut
	existing.RequestCount += stat.RequestCount
	existing.CacheHitCount += stat.CacheHitCount
	return r.db.Save(&existing).Error
}

func (r *BandwidthStatRepository) FindByTenantAndPeriod(tenantID, period string, from, to time.Time) ([]model.BandwidthStat, error) {
	var stats []model.BandwidthStat
	err := r.db.Where("tenant_id = ? AND period = ? AND period_start >= ? AND period_start < ?",
		tenantID, period, from, to).
		Order("period_start ASC").
		Find(&stats).Error
	return stats, err
}

func (r *BandwidthStatRepository) GetTotalByTenant(tenantID string) (*model.BandwidthStat, error) {
	var result struct {
		BytesIn       int64
		BytesOut      int64
		RequestCount  int64
		CacheHitCount int64
	}
	err := r.db.Model(&model.BandwidthStat{}).
		Where("tenant_id = ?", tenantID).
		Select("SUM(bytes_in) as bytes_in, SUM(bytes_out) as bytes_out, SUM(request_count) as request_count, SUM(cache_hit_count) as cache_hit_count").
		Scan(&result).Error
	if err != nil {
		return nil, fmt.Errorf("统计失败: %w", err)
	}
	return &model.BandwidthStat{
		TenantID:      tenantID,
		BytesIn:       result.BytesIn,
		BytesOut:      result.BytesOut,
		RequestCount:  result.RequestCount,
		CacheHitCount: result.CacheHitCount,
	}, nil
}
