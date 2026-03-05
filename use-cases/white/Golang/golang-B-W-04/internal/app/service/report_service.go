package service

import (
	"fmt"
	"time"

	"github.com/example/golang-rce-4/internal/app/model"
	"github.com/example/golang-rce-4/internal/app/repository"
	"github.com/example/golang-rce-4/internal/app/util"
)

type ReportService struct {
	reportRepo *repository.ReportRepository
	taskRepo   *repository.AnalysisTaskRepository
	issueRepo  *repository.AnalysisIssueRepository
}

func NewReportService(
	reportRepo *repository.ReportRepository,
	taskRepo *repository.AnalysisTaskRepository,
	issueRepo *repository.AnalysisIssueRepository,
) *ReportService {
	return &ReportService{
		reportRepo: reportRepo,
		taskRepo:   taskRepo,
		issueRepo:  issueRepo,
	}
}

func (s *ReportService) GenerateReport(req *model.CreateReportRequest) (*model.QualityReport, error) {
	format := req.Format
	if format == "" {
		format = model.ReportFormatJSON
	}
	if err := util.ValidateReportFormat(format); err != nil {
		return nil, err
	}

	task, err := s.taskRepo.FindByID(req.TaskID)
	if err != nil {
		return nil, fmt.Errorf("分析任务不存在: %w", err)
	}

	issueCount, _ := s.issueRepo.CountByTaskID(req.TaskID)

	report := &model.QualityReport{
		TenantID:    util.SanitizeTenantID(req.TenantID),
		ProjectName: task.ProjectName,
		TaskID:      req.TaskID,
		Format:      format,
		Status:      model.ReportStatusDraft,
		TotalIssues: int(issueCount),
	}

	if issueCount > 0 {
		report.Score = 100.0 * (1.0 - float64(issueCount)/100.0)
		if report.Score < 0 {
			report.Score = 0
		}
	} else {
		report.Score = 100.0
	}

	if err := s.reportRepo.Create(report); err != nil {
		return nil, fmt.Errorf("创建报告失败: %w", err)
	}

	now := time.Now()
	report.Status = model.ReportStatusGenerated
	report.GeneratedAt = &now
	s.reportRepo.Update(report)

	return report, nil
}

func (s *ReportService) GetReport(id uint) (*model.QualityReport, error) {
	return s.reportRepo.FindByID(id)
}

func (s *ReportService) ListReports(tenantID string, limit, offset int) ([]model.QualityReport, error) {
	return s.reportRepo.FindByTenantID(util.SanitizeTenantID(tenantID), limit, offset)
}
