package repository

import (
	"github.com/example/golang-D-2/internal/app/model"
	"gorm.io/gorm"
)

type ImageProxyRepository struct {
	db *gorm.DB
}

func NewImageProxyRepository(db *gorm.DB) *ImageProxyRepository {
	return &ImageProxyRepository{db: db}
}

func (r *ImageProxyRepository) Create(cfg *model.ImageProxyConfig) error {
	return r.db.Create(cfg).Error
}

func (r *ImageProxyRepository) FindByID(id uint) (*model.ImageProxyConfig, error) {
	var cfg model.ImageProxyConfig
	err := r.db.First(&cfg, id).Error
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (r *ImageProxyRepository) FindByTenantID(tenantID string, limit, offset int) ([]model.ImageProxyConfig, error) {
	var cfgs []model.ImageProxyConfig
	err := r.db.Where("tenant_id = ?", tenantID).Order("created_at DESC").Limit(limit).Offset(offset).Find(&cfgs).Error
	return cfgs, err
}

func (r *ImageProxyRepository) FindByStatus(status string, limit int) ([]model.ImageProxyConfig, error) {
	var cfgs []model.ImageProxyConfig
	err := r.db.Where("status = ?", status).Limit(limit).Find(&cfgs).Error
	return cfgs, err
}

func (r *ImageProxyRepository) Update(cfg *model.ImageProxyConfig) error {
	return r.db.Save(cfg).Error
}

func (r *ImageProxyRepository) Delete(id uint) error {
	return r.db.Delete(&model.ImageProxyConfig{}, id).Error
}

func (r *ImageProxyRepository) CountByTenantID(tenantID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.ImageProxyConfig{}).Where("tenant_id = ?", tenantID).Count(&count).Error
	return count, err
}

func (r *ImageProxyRepository) FindCachedBySourceURL(sourceURL string) (*model.ImageProxyConfig, error) {
	var cfg model.ImageProxyConfig
	err := r.db.Where("source_url = ? AND status = ?", sourceURL, model.ProxyStatusCached).First(&cfg).Error
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}
