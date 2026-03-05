package repository

import (
	"github.com/example/golang-path-traversal-1/internal/app/model"
	"gorm.io/gorm"
)

type TemplateRepository struct {
	db *gorm.DB
}

func NewTemplateRepository(db *gorm.DB) *TemplateRepository {
	return &TemplateRepository{db: db}
}

func (r *TemplateRepository) Create(t *model.Template) error {
	return r.db.Create(t).Error
}

func (r *TemplateRepository) FindByID(id uint) (*model.Template, error) {
	var t model.Template
	err := r.db.First(&t, id).Error
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *TemplateRepository) FindByTenantID(tenantID string, limit, offset int) ([]model.Template, error) {
	var ts []model.Template
	err := r.db.Where("tenant_id = ? AND status = ?", tenantID, model.TemplateStatusActive).Order("created_at DESC").Limit(limit).Offset(offset).Find(&ts).Error
	return ts, err
}

func (r *TemplateRepository) FindByCategory(tenantID, category string) ([]model.Template, error) {
	var ts []model.Template
	err := r.db.Where("tenant_id = ? AND category = ? AND status = ?", tenantID, category, model.TemplateStatusActive).Find(&ts).Error
	return ts, err
}

func (r *TemplateRepository) Update(t *model.Template) error {
	return r.db.Save(t).Error
}

func (r *TemplateRepository) Delete(id uint) error {
	return r.db.Model(&model.Template{}).Where("id = ?", id).Update("status", model.TemplateStatusInactive).Error
}

func (r *TemplateRepository) CountByTenantID(tenantID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.Template{}).Where("tenant_id = ? AND status != ?", tenantID, model.TemplateStatusInactive).Count(&count).Error
	return count, err
}

type DownloadRecordRepository struct {
	db *gorm.DB
}

func NewDownloadRecordRepository(db *gorm.DB) *DownloadRecordRepository {
	return &DownloadRecordRepository{db: db}
}

func (r *DownloadRecordRepository) Create(rec *model.TemplateDownloadRecord) error {
	return r.db.Create(rec).Error
}

func (r *DownloadRecordRepository) FindByTemplateID(templateID uint, limit, offset int) ([]model.TemplateDownloadRecord, error) {
	var recs []model.TemplateDownloadRecord
	err := r.db.Where("template_id = ?", templateID).Order("download_at DESC").Limit(limit).Offset(offset).Find(&recs).Error
	return recs, err
}

func (r *DownloadRecordRepository) CountByTemplateID(templateID uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.TemplateDownloadRecord{}).Where("template_id = ?", templateID).Count(&count).Error
	return count, err
}
