package service

import (
	"fmt"
	"time"
	"crmcontact01/internal/model"
	"crmcontact01/internal/repository"
)

type ReportService struct { repo *repository.ReportRepository }

func NewReportService(repo *repository.ReportRepository) *ReportService {
	return &ReportService{repo: repo}
}

func (s *ReportService) Generate(req *model.ReportRequest) (*model.ReportResponse, error) {
	start := req.StartDate
	end := req.EndDate
	if start.IsZero() { start = time.Now().AddDate(0, -1, 0) }
	if end.IsZero() { end = time.Now() }
	if end.Before(start) { return nil, fmt.Errorf("end_date must be after start_date") }

	metrics := make(map[string]int)
	var err error

	switch req.Type {
	case model.ReportTypeContacts:
		metrics["new_contacts"], err = s.repo.CountContactsInRange(start, end)
		if err != nil { return nil, err }
	case model.ReportTypeTags:
		metrics["new_tags"], err = s.repo.CountTagsInRange(start, end)
		if err != nil { return nil, err }
	case model.ReportTypeActivity:
		activityMap, err := s.repo.GetActivitySummary(start, end)
		if err != nil { return nil, err }
		for k, v := range activityMap { metrics[k] = v }
	default:
		return nil, fmt.Errorf("unknown report type: %s", req.Type)
	}

	period := fmt.Sprintf("%s to %s", start.Format("2006-01-02"), end.Format("2006-01-02"))
	return &model.ReportResponse{
		Success: true,
		Type:    req.Type,
		Summary: model.ReportSummary{
			Period:      period,
			Metrics:     metrics,
			GeneratedAt: time.Now(),
		},
	}, nil
}

func (s *ReportService) GetRecentActivity(limit int) ([]model.ActivityRecord, error) {
	if limit <= 0 { limit = 20 }
	if limit > 100 { limit = 100 }
	return s.repo.GetRecentActivity(limit)
}

func (s *ReportService) LogActivity(contactID, userID int64, actionType, details string) {
	_ = s.repo.LogActivity(contactID, userID, actionType, details)
}

func (s *ReportService) GetContactsByCompany() (map[string]int, error) {
	return s.repo.GetContactsByCompany()
}
