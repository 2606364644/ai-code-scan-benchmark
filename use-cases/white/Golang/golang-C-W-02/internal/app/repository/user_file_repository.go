package repository

import (
	"github.com/example/golang-path-traversal-2/internal/app/model"
	"gorm.io/gorm"
)

type UserFileRepository struct {
	db *gorm.DB
}

func NewUserFileRepository(db *gorm.DB) *UserFileRepository {
	return &UserFileRepository{db: db}
}

func (r *UserFileRepository) Create(f *model.UserFile) error {
	return r.db.Create(f).Error
}

func (r *UserFileRepository) FindByID(id uint) (*model.UserFile, error) {
	var f model.UserFile
	err := r.db.First(&f, id).Error
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *UserFileRepository) FindByTenantAndUser(tenantID, userID string, limit, offset int) ([]model.UserFile, error) {
	var files []model.UserFile
	err := r.db.Where("tenant_id = ? AND user_id = ? AND status = ?", tenantID, userID, model.FileStatusActive).Order("created_at DESC").Limit(limit).Offset(offset).Find(&files).Error
	return files, err
}

func (r *UserFileRepository) FindByTenantID(tenantID string, limit, offset int) ([]model.UserFile, error) {
	var files []model.UserFile
	err := r.db.Where("tenant_id = ? AND status = ?", tenantID, model.FileStatusActive).Order("created_at DESC").Limit(limit).Offset(offset).Find(&files).Error
	return files, err
}

func (r *UserFileRepository) Update(f *model.UserFile) error {
	return r.db.Save(f).Error
}

func (r *UserFileRepository) Delete(id uint) error {
	return r.db.Model(&model.UserFile{}).Where("id = ?", id).Update("status", model.FileStatusDeleted).Error
}

func (r *UserFileRepository) CountByTenantID(tenantID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.UserFile{}).Where("tenant_id = ? AND status = ?", tenantID, model.FileStatusActive).Count(&count).Error
	return count, err
}

func (r *UserFileRepository) SumSizeByTenantID(tenantID string) (int64, error) {
	var total int64
	err := r.db.Model(&model.UserFile{}).Where("tenant_id = ? AND status = ?", tenantID, model.FileStatusActive).Select("COALESCE(SUM(file_size), 0)").Scan(&total).Error
	return total, err
}
