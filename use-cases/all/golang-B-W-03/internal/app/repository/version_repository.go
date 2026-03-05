package repository

import (
	"github.com/example/golang-rce-3/internal/app/model"
	"gorm.io/gorm"
)

type VersionRepository struct {
	db *gorm.DB
}

func NewVersionRepository(db *gorm.DB) *VersionRepository {
	return &VersionRepository{db: db}
}

func (r *VersionRepository) Create(v *model.DocumentVersion) error {
	return r.db.Create(v).Error
}

func (r *VersionRepository) FindByID(id uint) (*model.DocumentVersion, error) {
	var v model.DocumentVersion
	err := r.db.First(&v, id).Error
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *VersionRepository) FindByDocumentID(documentID uint) ([]model.DocumentVersion, error) {
	var versions []model.DocumentVersion
	err := r.db.Where("document_id = ?", documentID).Order("version_num DESC").Find(&versions).Error
	return versions, err
}

func (r *VersionRepository) GetLatestVersionNum(documentID uint) (int, error) {
	var count int64
	err := r.db.Model(&model.DocumentVersion{}).Where("document_id = ?", documentID).Count(&count).Error
	return int(count), err
}

func (r *VersionRepository) DeleteByDocumentID(documentID uint) error {
	return r.db.Where("document_id = ?", documentID).Delete(&model.DocumentVersion{}).Error
}
