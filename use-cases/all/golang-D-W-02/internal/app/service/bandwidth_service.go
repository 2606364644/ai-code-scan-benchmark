package service

import (
	"fmt"
	"time"

	"github.com/example/golang-D-2/internal/app/model"
	"github.com/example/golang-D-2/internal/app/repository"
	"github.com/example/golang-D-2/internal/app/util"
)

type BandwidthService struct {
	bwRepo *repository.BandwidthStatRepository
}

func NewBandwidthService(bwRepo *repository.BandwidthStatRepository) *BandwidthService {
	return &BandwidthService{bwRepo: bwRepo}
}

func (s *BandwidthService) RecordRequest(tenantID string, bytesIn, bytesOut int64, cacheHit bool) error {
	tid := util.SanitizeTenantID(tenantID)
	now := time.Now()
	periodStart := time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), 0, 0, 0, now.Location())

	stat := &model.BandwidthStat{
		TenantID:     tid,
		Period:       model.BandwidthPeriodHourly,
		PeriodStart:  periodStart,
		BytesIn:      bytesIn,
		BytesOut:     bytesOut,
		RequestCount: 1,
	}
	if cacheHit {
		stat.CacheHitCount = 1
	}

	return s.bwRepo.Upsert(stat)
}

func (s *BandwidthService) GetHourlyStats(tenantID string, from, to time.Time) ([]model.BandwidthStat, error) {
	if from.IsZero() || to.IsZero() {
		return nil, fmt.Errorf("时间范围不能为空")
	}
	if to.Before(from) {
		return nil, fmt.Errorf("结束时间不能早于开始时间")
	}
	return s.bwRepo.FindByTenantAndPeriod(util.SanitizeTenantID(tenantID), model.BandwidthPeriodHourly, from, to)
}

func (s *BandwidthService) GetDailyStats(tenantID string, from, to time.Time) ([]model.BandwidthStat, error) {
	if to.Before(from) {
		return nil, fmt.Errorf("结束时间不能早于开始时间")
	}
	return s.bwRepo.FindByTenantAndPeriod(util.SanitizeTenantID(tenantID), model.PeriodDaily, from, to)
}

func (s *BandwidthService) GetTotalStats(tenantID string) (*model.BandwidthStat, error) {
	return s.bwRepo.GetTotalByTenant(util.SanitizeTenantID(tenantID))
}

func (s *BandwidthService) FormatStats(stat *model.BandwidthStat) map[string]interface{} {
	return map[string]interface{}{
		"tenant_id":       stat.TenantID,
		"bytes_in":        stat.BytesIn,
		"bytes_out":       stat.BytesOut,
		"bytes_in_fmt":    util.FormatBandwidthBytes(stat.BytesIn),
		"bytes_out_fmt":   util.FormatBandwidthBytes(stat.BytesOut),
		"request_count":   stat.RequestCount,
		"cache_hit_count": stat.CacheHitCount,
		"cache_hit_rate":  computeHitRate(stat.RequestCount, stat.CacheHitCount),
	}
}

func computeHitRate(total, hits int64) float64 {
	if total == 0 {
		return 0
	}
	return float64(hits) / float64(total) * 100
}
