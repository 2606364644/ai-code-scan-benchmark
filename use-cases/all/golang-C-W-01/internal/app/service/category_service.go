package service

import (
	"fmt"
	"strings"

	"github.com/example/golang-path-traversal-1/internal/app/model"
	"github.com/example/golang-path-traversal-1/internal/app/repository"
	"github.com/example/golang-path-traversal-1/internal/app/util"
)

type CategoryService struct {
	repo *repository.CategoryRepository
}

func NewCategoryService(repo *repository.CategoryRepository) *CategoryService {
	return &CategoryService{repo: repo}
}

func (s *CategoryService) CreateCategory(tenantID, name, code, description string) (*model.Category, error) {
	if err := util.ValidateCategoryName(name); err != nil {
		return nil, err
	}
	if err := util.ValidateCategoryCode(code); err != nil {
		return nil, err
	}

	cat := &model.Category{
		TenantID:    util.SanitizeTenantID(tenantID),
		Name:        strings.TrimSpace(name),
		Code:        code,
		Description: strings.TrimSpace(description),
		Status:      model.CategoryStatusActive,
	}
	if err := s.repo.Create(cat); err != nil {
		return nil, fmt.Errorf("创建分类失败: %w", err)
	}
	return cat, nil
}

func (s *CategoryService) ListCategories(tenantID string) ([]model.Category, error) {
	return s.repo.FindByTenantID(util.SanitizeTenantID(tenantID))
}

func (s *CategoryService) GetCategoryByCode(code string) (*model.Category, error) {
	if err := util.ValidateCategoryCode(code); err != nil {
		return nil, err
	}
	return s.repo.FindByCode(code)
}
