package repository

import (
	"github.com/example/golang-rce-2/internal/app/model"
	"gorm.io/gorm"
)

type ReportRepository struct {
	db *gorm.DB
}

func NewReportRepository(db *gorm.DB) *ReportRepository {
	return &ReportRepository{db: db}
}

func (r *ReportRepository) Create(report *model.QualityReport) error {
	return r.db.Create(report).Error
}

func (r *ReportRepository) FindByID(id uint) (*model.QualityReport, error) {
	var report model.QualityReport
	err := r.db.First(&report, id).Error
	if err != nil {
		return nil, err
	}
	return &report, nil
}

func (r *ReportRepository) FindByTaskID(taskID uint) (*model.QualityReport, error) {
	var report model.QualityReport
	err := r.db.Where("task_id = ?", taskID).First(&report).Error
	if err != nil {
		return nil, err
	}
	return &report, nil
}

func (r *ReportRepository) FindByTenantID(tenantID string, limit, offset int) ([]model.QualityReport, error) {
	var reports []model.QualityReport
	err := r.db.Where("tenant_id = ?", tenantID).Order("created_at DESC").Limit(limit).Offset(offset).Find(&reports).Error
	return reports, err
}

func (r *ReportRepository) Update(report *model.QualityReport) error {
	return r.db.Save(report).Error
}

func (r *ReportRepository) Delete(id uint) error {
	return r.db.Delete(&model.QualityReport{}, id).Error
}
