package repository

import (
	"github.com/example/golang-path-traversal-1/internal/app/model"
	"gorm.io/gorm"
)

type TemplateVersionRepository struct {
	db *gorm.DB
}

func NewTemplateVersionRepository(db *gorm.DB) *TemplateVersionRepository {
	return &TemplateVersionRepository{db: db}
}

func (r *TemplateVersionRepository) Create(v *model.TemplateVersion) error {
	return r.db.Create(v).Error
}

func (r *TemplateVersionRepository) FindByID(id uint) (*model.TemplateVersion, error) {
	var v model.TemplateVersion
	err := r.db.First(&v, id).Error
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *TemplateVersionRepository) FindByTemplateID(templateID uint) ([]model.TemplateVersion, error) {
	var vs []model.TemplateVersion
	err := r.db.Where("template_id = ? AND status = ?", templateID, model.VersionStatusActive).
		Order("version_num DESC").Find(&vs).Error
	return vs, err
}

func (r *TemplateVersionRepository) GetLatestVersionNum(templateID uint) (int, error) {
	var v model.TemplateVersion
	err := r.db.Where("template_id = ?", templateID).Order("version_num DESC").First(&v).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return 0, nil
		}
		return 0, err
	}
	return v.VersionNum, nil
}

func (r *TemplateVersionRepository) Delete(id uint) error {
	return r.db.Model(&model.TemplateVersion{}).Where("id = ?", id).
		Update("status", model.VersionStatusArchived).Error
}
