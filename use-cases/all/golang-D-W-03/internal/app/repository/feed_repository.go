package repository

import (
	"github.com/example/golang-D-3/internal/app/model"
	"gorm.io/gorm"
)

type FeedSourceRepository struct {
	db *gorm.DB
}

func NewFeedSourceRepository(db *gorm.DB) *FeedSourceRepository {
	return &FeedSourceRepository{db: db}
}

func (r *FeedSourceRepository) Create(source *model.FeedSource) error {
	return r.db.Create(source).Error
}

func (r *FeedSourceRepository) FindByID(id uint) (*model.FeedSource, error) {
	var source model.FeedSource
	err := r.db.First(&source, id).Error
	if err != nil {
		return nil, err
	}
	return &source, nil
}

func (r *FeedSourceRepository) FindByTenantID(tenantID string) ([]model.FeedSource, error) {
	var sources []model.FeedSource
	err := r.db.Where("tenant_id = ? AND status = ?", tenantID, model.FeedStatusActive).Find(&sources).Error
	return sources, err
}

func (r *FeedSourceRepository) Update(source *model.FeedSource) error {
	return r.db.Save(source).Error
}

func (r *FeedSourceRepository) Delete(id uint) error {
	return r.db.Model(&model.FeedSource{}).Where("id = ?", id).Update("status", model.FeedStatusInactive).Error
}

func (r *FeedSourceRepository) CountByTenantID(tenantID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.FeedSource{}).Where("tenant_id = ? AND status != ?", tenantID, model.FeedStatusInactive).Count(&count).Error
	return count, err
}

type FeedItemRepository struct {
	db *gorm.DB
}

func NewFeedItemRepository(db *gorm.DB) *FeedItemRepository {
	return &FeedItemRepository{db: db}
}

func (r *FeedItemRepository) BulkCreate(items []model.FeedItem) error {
	if len(items) == 0 {
		return nil
	}
	return r.db.CreateInBatches(items, 50).Error
}

func (r *FeedItemRepository) FindBySourceID(sourceID uint, limit, offset int) ([]model.FeedItem, error) {
	var items []model.FeedItem
	err := r.db.Where("source_id = ?", sourceID).Order("published_at DESC").Limit(limit).Offset(offset).Find(&items).Error
	return items, err
}

func (r *FeedItemRepository) FindByTenantID(tenantID string, limit, offset int) ([]model.FeedItem, error) {
	var items []model.FeedItem
	err := r.db.Where("tenant_id = ?", tenantID).Order("published_at DESC").Limit(limit).Offset(offset).Find(&items).Error
	return items, err
}

func (r *FeedItemRepository) ExistsByGUID(guid string) (bool, error) {
	var count int64
	err := r.db.Model(&model.FeedItem{}).Where("guid = ?", guid).Count(&count).Error
	return count > 0, err
}

func (r *FeedItemRepository) DeleteBySourceID(sourceID uint) error {
	return r.db.Where("source_id = ?", sourceID).Delete(&model.FeedItem{}).Error
}
