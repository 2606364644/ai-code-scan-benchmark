package repository

import (
	"fmt"

	"github.com/example/golang-path-traversal-3/internal/app/model"
	"gorm.io/gorm"
)

type AuditReportRepository struct {
	db *gorm.DB
}

func NewAuditReportRepository(db *gorm.DB) *AuditReportRepository {
	return &AuditReportRepository{db: db}
}

func (r *AuditReportRepository) Create(report *model.AuditReport) error {
	return r.db.Create(report).Error
}

func (r *AuditReportRepository) FindByID(id uint) (*model.AuditReport, error) {
	var report model.AuditReport
	if err := r.db.First(&report, id).Error; err != nil {
		return nil, fmt.Errorf("报告不存在: %w", err)
	}
	return &report, nil
}

func (r *AuditReportRepository) FindByTenantID(tenantID string, limit, offset int) ([]model.AuditReport, error) {
	var reports []model.AuditReport
	err := r.db.Where("tenant_id = ?", tenantID).
		Order("created_at DESC").
		Limit(limit).Offset(offset).
		Find(&reports).Error
	return reports, err
}

func (r *AuditReportRepository) FindBySourceJobID(jobID uint) ([]model.AuditReport, error) {
	var reports []model.AuditReport
	err := r.db.Where("source_job_id = ?", jobID).Find(&reports).Error
	return reports, err
}

func (r *AuditReportRepository) Update(report *model.AuditReport) error {
	return r.db.Save(report).Error
}

func (r *AuditReportRepository) Delete(id uint) error {
	return r.db.Delete(&model.AuditReport{}, id).Error
}
