package repository

import (
	"github.com/example/golang-D-3/internal/app/model"
	"gorm.io/gorm"
)

type FeedCategoryRepository struct {
	db *gorm.DB
}

func NewFeedCategoryRepository(db *gorm.DB) *FeedCategoryRepository {
	return &FeedCategoryRepository{db: db}
}

func (r *FeedCategoryRepository) Create(cat *model.FeedCategory) error {
	return r.db.Create(cat).Error
}

func (r *FeedCategoryRepository) FindByID(id uint) (*model.FeedCategory, error) {
	var cat model.FeedCategory
	if err := r.db.First(&cat, id).Error; err != nil {
		return nil, err
	}
	return &cat, nil
}

func (r *FeedCategoryRepository) FindByTenantID(tenantID string) ([]model.FeedCategory, error) {
	var cats []model.FeedCategory
	err := r.db.Where("tenant_id = ? AND enabled = ?", tenantID, true).
		Order("created_at DESC").Find(&cats).Error
	return cats, err
}

func (r *FeedCategoryRepository) Update(cat *model.FeedCategory) error {
	return r.db.Save(cat).Error
}

func (r *FeedCategoryRepository) Delete(id uint) error {
	return r.db.Delete(&model.FeedCategory{}, id).Error
}
