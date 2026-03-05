package service

import (
	"fmt"
	"strings"

	"github.com/example/golang-path-traversal-2/internal/app/model"
	"github.com/example/golang-path-traversal-2/internal/app/repository"
	"github.com/example/golang-path-traversal-2/internal/app/util"
)

type MediaCategoryService struct {
	repo *repository.MediaCategoryRepository
}

func NewMediaCategoryService(repo *repository.MediaCategoryRepository) *MediaCategoryService {
	return &MediaCategoryService{repo: repo}
}

func (s *MediaCategoryService) CreateCategory(tenantID, name, mediaType, description string) (*model.MediaCategory, error) {
	if err := util.ValidateMediaCategoryName(name); err != nil {
		return nil, err
	}
	if err := util.ValidateMediaType(mediaType); err != nil {
		return nil, err
	}

	cat := &model.MediaCategory{
		TenantID:    util.SanitizeTenantID(tenantID),
		Name:        strings.TrimSpace(name),
		MediaType:   strings.ToLower(mediaType),
		Description: strings.TrimSpace(description),
		Status:      model.MediaCategoryStatusActive,
	}
	if err := s.repo.Create(cat); err != nil {
		return nil, fmt.Errorf("创建媒体分类失败: %w", err)
	}
	return cat, nil
}

func (s *MediaCategoryService) ListCategories(tenantID string) ([]model.MediaCategory, error) {
	return s.repo.FindByTenantID(util.SanitizeTenantID(tenantID))
}

func (s *MediaCategoryService) GetCategoriesByType(tenantID, mediaType string) ([]model.MediaCategory, error) {
	if err := util.ValidateMediaType(mediaType); err != nil {
		return nil, err
	}
	return s.repo.FindByMediaType(util.SanitizeTenantID(tenantID), mediaType)
}
