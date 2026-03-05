package repository

import (
	"github.com/example/golang-path-traversal-3/internal/app/model"
	"gorm.io/gorm"
)

type LogExportRepository struct {
	db *gorm.DB
}

func NewLogExportRepository(db *gorm.DB) *LogExportRepository {
	return &LogExportRepository{db: db}
}

func (r *LogExportRepository) Create(job *model.LogExportJob) error {
	return r.db.Create(job).Error
}

func (r *LogExportRepository) FindByID(id uint) (*model.LogExportJob, error) {
	var job model.LogExportJob
	err := r.db.First(&job, id).Error
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *LogExportRepository) FindByTenantID(tenantID string, limit, offset int) ([]model.LogExportJob, error) {
	var jobs []model.LogExportJob
	err := r.db.Where("tenant_id = ?", tenantID).Order("created_at DESC").Limit(limit).Offset(offset).Find(&jobs).Error
	return jobs, err
}

func (r *LogExportRepository) FindByStatus(status string, limit int) ([]model.LogExportJob, error) {
	var jobs []model.LogExportJob
	err := r.db.Where("status = ?", status).Order("created_at ASC").Limit(limit).Find(&jobs).Error
	return jobs, err
}

func (r *LogExportRepository) Update(job *model.LogExportJob) error {
	return r.db.Save(job).Error
}

func (r *LogExportRepository) UpdateStatus(id uint, status string) error {
	return r.db.Model(&model.LogExportJob{}).Where("id = ?", id).Update("status", status).Error
}

func (r *LogExportRepository) Delete(id uint) error {
	return r.db.Delete(&model.LogExportJob{}, id).Error
}

func (r *LogExportRepository) CountByTenantID(tenantID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.LogExportJob{}).Where("tenant_id = ?", tenantID).Count(&count).Error
	return count, err
}

type LogFileInfoRepository struct {
	db *gorm.DB
}

func NewLogFileInfoRepository(db *gorm.DB) *LogFileInfoRepository {
	return &LogFileInfoRepository{db: db}
}

func (r *LogFileInfoRepository) Upsert(info *model.LogFileInfo) error {
	return r.db.Save(info).Error
}

func (r *LogFileInfoRepository) FindByTenantID(tenantID string, limit, offset int) ([]model.LogFileInfo, error) {
	var infos []model.LogFileInfo
	err := r.db.Where("tenant_id = ?", tenantID).Order("modified_at DESC").Limit(limit).Offset(offset).Find(&infos).Error
	return infos, err
}

func (r *LogFileInfoRepository) FindByFileName(tenantID, fileName string) (*model.LogFileInfo, error) {
	var info model.LogFileInfo
	err := r.db.Where("tenant_id = ? AND file_name = ?", tenantID, fileName).First(&info).Error
	if err != nil {
		return nil, err
	}
	return &info, nil
}

func (r *LogFileInfoRepository) CountByTenantID(tenantID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.LogFileInfo{}).Where("tenant_id = ?", tenantID).Count(&count).Error
	return count, err
}
