package service

import (
	"fmt"
	"hrsearch04/internal/model"
	"hrsearch04/internal/repository"
	"hrsearch04/internal/util"
)

type searchHandlerFunc func(req *model.EmployeeSearchRequest) ([]model.Employee, error)

type EmployeeService struct {
	repo          *repository.EmployeeRepository
	searchHandlers map[string]searchHandlerFunc
}

func NewEmployeeService(repo *repository.EmployeeRepository) *EmployeeService {
	s := &EmployeeService{repo: repo}
	s.searchHandlers = map[string]searchHandlerFunc{
		"department": s.handleDepartmentSearch,
		"name":       s.handleNameSearch,
		"id":         s.handleIDSearch,
		"email":      s.handleEmailSearch,
	}
	return s
}

func (s *EmployeeService) Search(req *model.EmployeeSearchRequest) (*model.EmployeeSearchResponse, error) {
	handler, ok := s.searchHandlers[req.SearchType]
	if !ok {
		return &model.EmployeeSearchResponse{Success: false, Error: fmt.Sprintf("unknown search_type: %s", req.SearchType)}, nil
	}
	employees, err := handler(req)
	if err != nil { return &model.EmployeeSearchResponse{Success: false, Error: err.Error()}, nil }
	return &model.EmployeeSearchResponse{Success: true, Data: employees, Total: len(employees)}, nil
}

func (s *EmployeeService) handleDepartmentSearch(req *model.EmployeeSearchRequest) ([]model.Employee, error) {
	if req.Department == "" { return nil, fmt.Errorf("department is required") }

	return s.repo.FindByDepartmentRaw(req.Department)
}

func (s *EmployeeService) handleNameSearch(req *model.EmployeeSearchRequest) ([]model.Employee, error) {
	if !util.ValidateName(req.Name) { return nil, fmt.Errorf("valid name is required") }
	return s.repo.FindByName(req.Name)
}

func (s *EmployeeService) handleIDSearch(req *model.EmployeeSearchRequest) ([]model.Employee, error) {
	if req.ID <= 0 { return nil, fmt.Errorf("valid id is required") }
	emp, err := s.repo.FindByID(req.ID)
	if err != nil { return nil, err }
	return []model.Employee{*emp}, nil
}

func (s *EmployeeService) handleEmailSearch(req *model.EmployeeSearchRequest) ([]model.Employee, error) {
	if !util.ValidateEmail(req.Email) { return nil, fmt.Errorf("valid email is required") }
	emp, err := s.repo.FindByEmail(req.Email)
	if err != nil { return nil, err }
	return []model.Employee{*emp}, nil
}
