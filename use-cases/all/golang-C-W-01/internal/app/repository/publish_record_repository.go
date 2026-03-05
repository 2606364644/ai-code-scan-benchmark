package repository

import (
	"github.com/example/golang-path-traversal-1/internal/app/model"
	"gorm.io/gorm"
)

type PublishRecordRepository struct {
	db *gorm.DB
}

func NewPublishRecordRepository(db *gorm.DB) *PublishRecordRepository {
	return &PublishRecordRepository{db: db}
}

func (r *PublishRecordRepository) Create(record *model.PublishRecord) error {
	return r.db.Create(record).Error
}

func (r *PublishRecordRepository) FindByTemplateID(templateID uint, limit, offset int) ([]model.PublishRecord, error) {
	var records []model.PublishRecord
	err := r.db.Where("template_id = ?", templateID).Order("created_at DESC").Limit(limit).Offset(offset).Find(&records).Error
	return records, err
}

func (r *PublishRecordRepository) FindLatestByTemplateID(templateID uint) (*model.PublishRecord, error) {
	var record model.PublishRecord
	err := r.db.Where("template_id = ? AND status = ?", templateID, model.PublishStatusPublished).
		Order("created_at DESC").First(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (r *PublishRecordRepository) Update(record *model.PublishRecord) error {
	return r.db.Save(record).Error
}
