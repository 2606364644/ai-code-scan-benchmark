package service

import (
	"ecommerceproduct02/internal/model"
	"ecommerceproduct02/internal/repository"
)

type CategoryService struct { repo *repository.CategoryRepository }

func NewCategoryService(repo *repository.CategoryRepository) *CategoryService {
	return &CategoryService{repo: repo}
}

func (s *CategoryService) ListAll() ([]model.Category, error) { return s.repo.ListAll() }
