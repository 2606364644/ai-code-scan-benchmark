package service

import (
	"fmt"
	"strings"
	"time"

	"github.com/example/golang-path-traversal-3/internal/app/model"
	"github.com/example/golang-path-traversal-3/internal/app/repository"
	"github.com/example/golang-path-traversal-3/internal/app/util"
)

type AuditReportService struct {
	reportRepo *repository.AuditReportRepository
	exportRepo *repository.LogExportRepository
	outputDir  string
}

func NewAuditReportService(
	reportRepo *repository.AuditReportRepository,
	exportRepo *repository.LogExportRepository,
	outputDir string,
) *AuditReportService {
	return &AuditReportService{
		reportRepo: reportRepo,
		exportRepo: exportRepo,
		outputDir:  outputDir,
	}
}

func (s *AuditReportService) CreateReport(req *model.CreateReportRequest) (*model.AuditReport, error) {
	if err := util.ValidateCreateReportRequest(req); err != nil {
		return nil, err
	}

	format := strings.ToLower(req.Format)
	if format == "" {
		format = model.ReportFormatPDF
	}

	report := &model.AuditReport{
		TenantID:    util.SanitizeTenantID(req.TenantID),
		OperatorID:  req.OperatorID,
		Title:       strings.TrimSpace(req.Title),
		Format:      format,
		Status:      model.ReportStatusDraft,
		SourceJobID: req.SourceJobID,
	}

	if err := s.reportRepo.Create(report); err != nil {
		return nil, fmt.Errorf("创建报告失败: %w", err)
	}
	return report, nil
}

func (s *AuditReportService) GenerateReport(reportID uint) (*model.AuditReport, error) {
	report, err := s.reportRepo.FindByID(reportID)
	if err != nil {
		return nil, err
	}

	if report.SourceJobID > 0 {
		job, jobErr := s.exportRepo.FindByID(report.SourceJobID)
		if jobErr == nil {
			report.Summary = util.BuildReportSummary(job)

			violations := util.CheckExportJobCompliance(job)
			complianceNote := util.FormatComplianceReport(violations)
			report.Summary += "\n\n" + complianceNote
		}
	}

	outputPath := util.BuildReportOutputPath(s.outputDir, report.ID, report.Format)
	now := time.Now()
	report.OutputPath = outputPath
	report.Status = model.ReportStatusGenerated
	report.GeneratedAt = &now

	if err := s.reportRepo.Update(report); err != nil {
		return nil, fmt.Errorf("更新报告失败: %w", err)
	}
	return report, nil
}

func (s *AuditReportService) GetReport(id uint) (*model.AuditReport, error) {
	return s.reportRepo.FindByID(id)
}

func (s *AuditReportService) ListReports(tenantID string, limit, offset int) ([]model.AuditReport, error) {
	return s.reportRepo.FindByTenantID(util.SanitizeTenantID(tenantID), limit, offset)
}

func (s *AuditReportService) DeleteReport(id uint) error {
	return s.reportRepo.Delete(id)
}
