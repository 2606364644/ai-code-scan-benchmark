package repository

import (
	"github.com/example/golang-rce-3/internal/app/model"
	"gorm.io/gorm"
)

type DocumentRepository struct {
	db *gorm.DB
}

func NewDocumentRepository(db *gorm.DB) *DocumentRepository {
	return &DocumentRepository{db: db}
}

func (r *DocumentRepository) Create(doc *model.Document) error {
	return r.db.Create(doc).Error
}

func (r *DocumentRepository) FindByID(id uint) (*model.Document, error) {
	var doc model.Document
	err := r.db.First(&doc, id).Error
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func (r *DocumentRepository) FindByTenantID(tenantID string, limit, offset int) ([]model.Document, error) {
	var docs []model.Document
	err := r.db.Where("tenant_id = ? AND status != ?", tenantID, model.DocumentStatusDeleted).
		Order("created_at DESC").Limit(limit).Offset(offset).Find(&docs).Error
	return docs, err
}

func (r *DocumentRepository) FindByCategory(tenantID, category string) ([]model.Document, error) {
	var docs []model.Document
	err := r.db.Where("tenant_id = ? AND category = ? AND status = ?", tenantID, category, model.DocumentStatusActive).Find(&docs).Error
	return docs, err
}

func (r *DocumentRepository) Update(doc *model.Document) error {
	return r.db.Save(doc).Error
}

func (r *DocumentRepository) Delete(id uint) error {
	return r.db.Model(&model.Document{}).Where("id = ?", id).Update("status", model.DocumentStatusDeleted).Error
}

func (r *DocumentRepository) CountByTenantID(tenantID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.Document{}).Where("tenant_id = ? AND status != ?", tenantID, model.DocumentStatusDeleted).Count(&count).Error
	return count, err
}
