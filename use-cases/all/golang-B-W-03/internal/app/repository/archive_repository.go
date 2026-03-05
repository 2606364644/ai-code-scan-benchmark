package repository

import (
	"github.com/example/golang-rce-3/internal/app/model"
	"gorm.io/gorm"
)

type ArchiveJobRepository struct {
	db *gorm.DB
}

func NewArchiveJobRepository(db *gorm.DB) *ArchiveJobRepository {
	return &ArchiveJobRepository{db: db}
}

func (r *ArchiveJobRepository) Create(job *model.ArchiveJob) error {
	return r.db.Create(job).Error
}

func (r *ArchiveJobRepository) FindByID(id uint) (*model.ArchiveJob, error) {
	var job model.ArchiveJob
	err := r.db.First(&job, id).Error
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *ArchiveJobRepository) FindByTenantID(tenantID string, limit, offset int) ([]model.ArchiveJob, error) {
	var jobs []model.ArchiveJob
	err := r.db.Where("tenant_id = ?", tenantID).Order("created_at DESC").Limit(limit).Offset(offset).Find(&jobs).Error
	return jobs, err
}

func (r *ArchiveJobRepository) FindExpired(limit int) ([]model.ArchiveJob, error) {
	var jobs []model.ArchiveJob
	err := r.db.Where("status = ? AND expires_at < NOW()", model.ArchiveStatusReady).Limit(limit).Find(&jobs).Error
	return jobs, err
}

func (r *ArchiveJobRepository) Update(job *model.ArchiveJob) error {
	return r.db.Save(job).Error
}

func (r *ArchiveJobRepository) UpdateStatus(id uint, status string) error {
	return r.db.Model(&model.ArchiveJob{}).Where("id = ?", id).Update("status", status).Error
}

func (r *ArchiveJobRepository) Delete(id uint) error {
	return r.db.Delete(&model.ArchiveJob{}, id).Error
}

func (r *ArchiveJobRepository) CountByTenantID(tenantID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.ArchiveJob{}).Where("tenant_id = ?", tenantID).Count(&count).Error
	return count, err
}

type ArchiveFileRepository struct {
	db *gorm.DB
}

func NewArchiveFileRepository(db *gorm.DB) *ArchiveFileRepository {
	return &ArchiveFileRepository{db: db}
}

func (r *ArchiveFileRepository) BulkCreate(files []model.ArchiveFile) error {
	if len(files) == 0 {
		return nil
	}
	return r.db.CreateInBatches(files, 100).Error
}

func (r *ArchiveFileRepository) FindByJobID(jobID uint) ([]model.ArchiveFile, error) {
	var files []model.ArchiveFile
	err := r.db.Where("job_id = ?", jobID).Find(&files).Error
	return files, err
}

func (r *ArchiveFileRepository) DeleteByJobID(jobID uint) error {
	return r.db.Where("job_id = ?", jobID).Delete(&model.ArchiveFile{}).Error
}
