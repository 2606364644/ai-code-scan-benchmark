package repository

import (
	"github.com/example/golang-path-traversal-1/internal/app/model"
	"gorm.io/gorm"
)

type CategoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) Create(cat *model.Category) error {
	return r.db.Create(cat).Error
}

func (r *CategoryRepository) FindByID(id uint) (*model.Category, error) {
	var cat model.Category
	err := r.db.First(&cat, id).Error
	if err != nil {
		return nil, err
	}
	return &cat, nil
}

func (r *CategoryRepository) FindByTenantID(tenantID string) ([]model.Category, error) {
	var cats []model.Category
	err := r.db.Where("tenant_id = ? AND status = ?", tenantID, model.CategoryStatusActive).Order("name ASC").Find(&cats).Error
	return cats, err
}

func (r *CategoryRepository) FindByCode(code string) (*model.Category, error) {
	var cat model.Category
	err := r.db.Where("code = ?", code).First(&cat).Error
	if err != nil {
		return nil, err
	}
	return &cat, nil
}

func (r *CategoryRepository) Update(cat *model.Category) error {
	return r.db.Save(cat).Error
}

func (r *CategoryRepository) Delete(id uint) error {
	return r.db.Model(&model.Category{}).Where("id = ?", id).Update("status", model.CategoryStatusInactive).Error
}
