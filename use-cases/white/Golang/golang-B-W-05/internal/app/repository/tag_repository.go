package repository

import (
	"github.com/example/golang-rce-5/internal/app/model"
	"gorm.io/gorm"
)

type TagRepository struct {
	db *gorm.DB
}

func NewTagRepository(db *gorm.DB) *TagRepository {
	return &TagRepository{db: db}
}

func (r *TagRepository) Create(tag *model.DocumentTag) error {
	return r.db.Create(tag).Error
}

func (r *TagRepository) FindByDocumentID(documentID uint) ([]model.DocumentTag, error) {
	var tags []model.DocumentTag
	err := r.db.Where("document_id = ?", documentID).Order("created_at ASC").Find(&tags).Error
	return tags, err
}

func (r *TagRepository) FindByTenantID(tenantID string) ([]model.DocumentTag, error) {
	var tags []model.DocumentTag
	err := r.db.Where("tenant_id = ?", tenantID).Order("created_at DESC").Find(&tags).Error
	return tags, err
}

func (r *TagRepository) Delete(id uint) error {
	return r.db.Delete(&model.DocumentTag{}, id).Error
}

func (r *TagRepository) DeleteByDocumentID(documentID uint) error {
	return r.db.Where("document_id = ?", documentID).Delete(&model.DocumentTag{}).Error
}

func (r *TagRepository) CountByDocumentID(documentID uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.DocumentTag{}).Where("document_id = ?", documentID).Count(&count).Error
	return count, err
}
