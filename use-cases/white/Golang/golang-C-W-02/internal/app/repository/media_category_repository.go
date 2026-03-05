package repository

import (
	"github.com/example/golang-path-traversal-2/internal/app/model"
	"gorm.io/gorm"
)

type MediaCategoryRepository struct {
	db *gorm.DB
}

func NewMediaCategoryRepository(db *gorm.DB) *MediaCategoryRepository {
	return &MediaCategoryRepository{db: db}
}

func (r *MediaCategoryRepository) Create(cat *model.MediaCategory) error {
	return r.db.Create(cat).Error
}

func (r *MediaCategoryRepository) FindByID(id uint) (*model.MediaCategory, error) {
	var cat model.MediaCategory
	err := r.db.First(&cat, id).Error
	if err != nil {
		return nil, err
	}
	return &cat, nil
}

func (r *MediaCategoryRepository) FindByTenantID(tenantID string) ([]model.MediaCategory, error) {
	var cats []model.MediaCategory
	err := r.db.Where("tenant_id = ? AND status = ?", tenantID, model.MediaCategoryStatusActive).Find(&cats).Error
	return cats, err
}

func (r *MediaCategoryRepository) FindByMediaType(tenantID, mediaType string) ([]model.MediaCategory, error) {
	var cats []model.MediaCategory
	err := r.db.Where("tenant_id = ? AND media_type = ? AND status = ?", tenantID, mediaType, model.MediaCategoryStatusActive).Find(&cats).Error
	return cats, err
}

func (r *MediaCategoryRepository) Update(cat *model.MediaCategory) error {
	return r.db.Save(cat).Error
}
