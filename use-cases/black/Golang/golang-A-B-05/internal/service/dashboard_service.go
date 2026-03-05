package service

import (
	"fmt"
	"time"

	"analytics05/internal/model"
	"analytics05/internal/repository"
	"analytics05/internal/util"
)

type DashboardService struct {
	repo  *repository.DashboardRepository
	cache *util.MemoryCache
}

func NewDashboardService(repo *repository.DashboardRepository) *DashboardService {
	return &DashboardService{
		repo:  repo,
		cache: util.NewMemoryCache(128),
	}
}

func (s *DashboardService) GetStats() (*model.DashboardStats, error) {
	const cacheKey = "dashboard:stats"

	if cached, ok := s.cache.Get(cacheKey); ok {
		if stats, ok := cached.(*model.DashboardStats); ok {
			return stats, nil
		}
	}

	stats, err := s.repo.GetStats()
	if err != nil {
		return nil, err
	}

	s.cache.Set(cacheKey, stats, 5*time.Minute)
	return stats, nil
}

func (s *DashboardService) GetTrend(metric string, days int) (*model.TrendResponse, error) {
	if days <= 0 || days > 365 {
		days = 30
	}

	cacheKey := fmt.Sprintf("dashboard:trend:%s:%d", metric, days)
	if cached, ok := s.cache.Get(cacheKey); ok {
		if resp, ok := cached.(*model.TrendResponse); ok {
			return resp, nil
		}
	}

	points, err := s.repo.GetTrend(metric, days)
	if err != nil {
		return nil, err
	}

	resp := &model.TrendResponse{Metric: metric, Points: points}
	s.cache.Set(cacheKey, resp, 10*time.Minute)
	return resp, nil
}

func (s *DashboardService) GetKPI(period string) (*model.SalesKPI, error) {
	if period == "" {
		period = time.Now().Format("2006-01")
	}

	cacheKey := "dashboard:kpi:" + period
	if cached, ok := s.cache.Get(cacheKey); ok {
		if kpi, ok := cached.(*model.SalesKPI); ok {
			return kpi, nil
		}
	}

	kpi, err := s.repo.GetKPI(period)
	if err != nil {
		return nil, err
	}

	s.cache.Set(cacheKey, kpi, 15*time.Minute)
	return kpi, nil
}
