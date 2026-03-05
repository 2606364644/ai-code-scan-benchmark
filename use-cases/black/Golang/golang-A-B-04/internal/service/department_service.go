package service

import (
	"hrsearch04/internal/model"
	"hrsearch04/internal/repository"
)

type DepartmentService struct { repo *repository.DepartmentRepository }

func NewDepartmentService(repo *repository.DepartmentRepository) *DepartmentService { return &DepartmentService{repo: repo} }

func (s *DepartmentService) ListAll() ([]model.Department, error) { return s.repo.ListAll() }
