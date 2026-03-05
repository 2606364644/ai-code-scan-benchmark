package service

import (
	"fmt"
	"strings"

	"github.com/example/golang-D-3/internal/app/model"
	"github.com/example/golang-D-3/internal/app/repository"
	"github.com/example/golang-D-3/internal/app/util"
)

type FeedCategoryService struct {
	repo *repository.FeedCategoryRepository
}

func NewFeedCategoryService(repo *repository.FeedCategoryRepository) *FeedCategoryService {
	return &FeedCategoryService{repo: repo}
}

func (s *FeedCategoryService) CreateCategory(req *model.CreateFeedCategoryRequest) (*model.FeedCategory, error) {
	if err := util.ValidateFeedCategory(req.Category); err != nil {
		return nil, err
	}

	cat := &model.FeedCategory{
		TenantID:    util.SanitizeTenantID(req.TenantID),
		Name:        strings.TrimSpace(req.Name),
		Category:    strings.ToLower(req.Category),
		Description: util.TruncateString(req.Description, 256),
		Enabled:     true,
	}

	if err := s.repo.Create(cat); err != nil {
		return nil, fmt.Errorf("创建分类失败: %w", err)
	}
	return cat, nil
}

func (s *FeedCategoryService) GetCategory(id uint) (*model.FeedCategory, error) {
	return s.repo.FindByID(id)
}

func (s *FeedCategoryService) ListCategories(tenantID string) ([]model.FeedCategory, error) {
	return s.repo.FindByTenantID(util.SanitizeTenantID(tenantID))
}

func (s *FeedCategoryService) UpdateCategory(id uint, name, description string, enabled bool) (*model.FeedCategory, error) {
	cat, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if name != "" {
		cat.Name = strings.TrimSpace(name)
	}
	if description != "" {
		cat.Description = util.TruncateString(description, 256)
	}
	cat.Enabled = enabled

	if err := s.repo.Update(cat); err != nil {
		return nil, fmt.Errorf("更新分类失败: %w", err)
	}
	return cat, nil
}

func (s *FeedCategoryService) DeleteCategory(id uint) error {
	return s.repo.Delete(id)
}
