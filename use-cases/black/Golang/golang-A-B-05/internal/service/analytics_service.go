package service

import (
	"errors"

	"analytics05/internal/model"
	"analytics05/internal/repository"
	"analytics05/internal/util"
)

type opFunc func(req *model.ReportRequest) (*model.ReportResponse, error)

type AnalyticsService struct {
	repo     *repository.AnalyticsRepository
	dispatch map[string]opFunc
}

func NewAnalyticsService(repo *repository.AnalyticsRepository) *AnalyticsService {
	svc := &AnalyticsService{repo: repo}
	svc.dispatch = map[string]opFunc{
		"group":   svc.handleGroup,
		"total":   svc.handleTotal,
		"trend":   svc.handleTrend,
		"top":     svc.handleTop,
		"pivot":   svc.handlePivot,
		"compare": svc.handleCompare,
	}
	return svc
}

func (s *AnalyticsService) Dispatch(req *model.ReportRequest) (*model.ReportResponse, error) {
	if err := util.ValidateReportSchema(req); err != nil {
		return nil, err
	}
	fn, ok := s.dispatch[req.OpType]
	if !ok {
		return nil, errors.New("unknown op_type: " + req.OpType)
	}
	return fn(req)
}

func (s *AnalyticsService) handleGroup(req *model.ReportRequest) (*model.ReportResponse, error) {
	if !util.ValidateGroupFieldPrefix(req.GroupField) {
		return nil, errors.New("invalid group_field")
	}
	rows, err := s.repo.GroupBy(req.GroupField)
	if err != nil {
		return nil, err
	}
	return &model.ReportResponse{
		OpType: "group",
		Rows:   rows,
		Meta:   &model.ReportMeta{RowCount: len(rows)},
	}, nil
}

func (s *AnalyticsService) handleTotal(_ *model.ReportRequest) (*model.ReportResponse, error) {
	total, err := s.repo.GetTotalRevenue()
	if err != nil {
		return nil, err
	}
	return &model.ReportResponse{OpType: "total", Total: total}, nil
}

func (s *AnalyticsService) handleTrend(_ *model.ReportRequest) (*model.ReportResponse, error) {
	count, err := s.repo.GetOrderCount("completed")
	if err != nil {
		return nil, err
	}
	return &model.ReportResponse{OpType: "trend", Total: float64(count)}, nil
}

func (s *AnalyticsService) handleTop(req *model.ReportRequest) (*model.ReportResponse, error) {
	limit := req.Limit
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	_, err := s.repo.GetTopProducts(limit)
	if err != nil {
		return nil, err
	}
	return &model.ReportResponse{OpType: "top", Message: "ok"}, nil
}

func (s *AnalyticsService) handlePivot(req *model.ReportRequest) (*model.ReportResponse, error) {
	startDate := req.StartDate
	endDate := req.EndDate
	if startDate == "" {
		startDate = "2000-01-01"
	}
	if endDate == "" {
		endDate = "2099-12-31"
	}
	rows, err := s.repo.GetSalesByRegion(startDate, endDate)
	if err != nil {
		return nil, err
	}
	var summaryRows []model.SummaryRow
	for _, r := range rows {
		summaryRows = append(summaryRows, model.SummaryRow{GroupKey: r.Region, Total: r.Total})
	}
	return &model.ReportResponse{
		OpType: "pivot",
		Rows:   summaryRows,
		Meta:   &model.ReportMeta{RowCount: len(summaryRows), StartDate: startDate, EndDate: endDate},
	}, nil
}

func (s *AnalyticsService) handleCompare(req *model.ReportRequest) (*model.ReportResponse, error) {
	days := 30
	if req.Limit > 0 && req.Limit <= 365 {
		days = req.Limit
	}
	data, err := s.repo.GetDailyRevenue(days)
	if err != nil {
		return nil, err
	}
	return &model.ReportResponse{
		OpType:  "compare",
		Message: "ok",
		Meta:    &model.ReportMeta{RowCount: len(data)},
	}, nil
}

func (s *AnalyticsService) GetSummary() (*model.AnalyticsSummary, error) {
	return s.repo.GetSummary()
}

func (s *AnalyticsService) GetRegionBreakdown(startDate, endDate string) ([]model.RegionRow, error) {
	return s.repo.GetSalesByRegion(startDate, endDate)
}
