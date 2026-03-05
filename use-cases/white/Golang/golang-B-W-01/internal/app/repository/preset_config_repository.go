package repository

import (
	"github.com/example/golang-rce-1/internal/app/model"
	"gorm.io/gorm"
)

type PresetConfigRepository struct {
	db *gorm.DB
}

func NewPresetConfigRepository(db *gorm.DB) *PresetConfigRepository {
	return &PresetConfigRepository{db: db}
}

func (r *PresetConfigRepository) Create(preset *model.PresetConfig) error {
	return r.db.Create(preset).Error
}

func (r *PresetConfigRepository) FindByID(id uint) (*model.PresetConfig, error) {
	var preset model.PresetConfig
	err := r.db.First(&preset, id).Error
	if err != nil {
		return nil, err
	}
	return &preset, nil
}

func (r *PresetConfigRepository) FindByName(name string) (*model.PresetConfig, error) {
	var preset model.PresetConfig
	err := r.db.Where("name = ?", name).First(&preset).Error
	if err != nil {
		return nil, err
	}
	return &preset, nil
}

func (r *PresetConfigRepository) FindByTenantID(tenantID string, limit, offset int) ([]model.PresetConfig, error) {
	var presets []model.PresetConfig
	err := r.db.Where("tenant_id = ?", tenantID).
		Order("created_at DESC").
		Limit(limit).Offset(offset).
		Find(&presets).Error
	return presets, err
}

func (r *PresetConfigRepository) FindActiveByTenantID(tenantID string) ([]model.PresetConfig, error) {
	var presets []model.PresetConfig
	err := r.db.Where("tenant_id = ? AND status = ?", tenantID, model.PresetConfigStatusActive).
		Order("name ASC").
		Find(&presets).Error
	return presets, err
}

func (r *PresetConfigRepository) Update(preset *model.PresetConfig) error {
	return r.db.Save(preset).Error
}

func (r *PresetConfigRepository) UpdateStatus(id uint, status string) error {
	return r.db.Model(&model.PresetConfig{}).Where("id = ?", id).Update("status", status).Error
}

func (r *PresetConfigRepository) Delete(id uint) error {
	return r.db.Delete(&model.PresetConfig{}, id).Error
}

func (r *PresetConfigRepository) CountByTenantID(tenantID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.PresetConfig{}).Where("tenant_id = ?", tenantID).Count(&count).Error
	return count, err
}
