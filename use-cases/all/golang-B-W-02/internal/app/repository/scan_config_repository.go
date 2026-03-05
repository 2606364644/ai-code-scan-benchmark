package repository

import (
	"github.com/example/golang-rce-2/internal/app/model"
	"gorm.io/gorm"
)

type ScanConfigRepository struct {
	db *gorm.DB
}

func NewScanConfigRepository(db *gorm.DB) *ScanConfigRepository {
	return &ScanConfigRepository{db: db}
}

func (r *ScanConfigRepository) Create(cfg *model.ScanConfig) error {
	return r.db.Create(cfg).Error
}

func (r *ScanConfigRepository) FindByID(id uint) (*model.ScanConfig, error) {
	var cfg model.ScanConfig
	err := r.db.First(&cfg, id).Error
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (r *ScanConfigRepository) FindByTenantID(tenantID string) ([]model.ScanConfig, error) {
	var cfgs []model.ScanConfig
	err := r.db.Where("tenant_id = ?", tenantID).Order("created_at DESC").Find(&cfgs).Error
	return cfgs, err
}

func (r *ScanConfigRepository) FindByTenantIDAndType(tenantID, scanType string) ([]model.ScanConfig, error) {
	var cfgs []model.ScanConfig
	err := r.db.Where("tenant_id = ? AND scan_type = ?", tenantID, scanType).Order("created_at DESC").Find(&cfgs).Error
	return cfgs, err
}

func (r *ScanConfigRepository) Update(cfg *model.ScanConfig) error {
	return r.db.Save(cfg).Error
}

func (r *ScanConfigRepository) Delete(id uint) error {
	return r.db.Delete(&model.ScanConfig{}, id).Error
}
