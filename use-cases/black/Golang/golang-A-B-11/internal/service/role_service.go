package service

import (
	"permission11/internal/model"
	"permission11/internal/repository"
	"permission11/internal/util"
)

type RoleService struct {
	roleRepo   *repository.RoleRepository
	permRepo   *repository.PermissionRepository
	tenantRepo *repository.TenantRepository
}

func NewRoleService(roleRepo *repository.RoleRepository, permRepo *repository.PermissionRepository, tenantRepo *repository.TenantRepository) *RoleService {
	return &RoleService{
		roleRepo:   roleRepo,
		permRepo:   permRepo,
		tenantRepo: tenantRepo,
	}
}

func (s *RoleService) GetRoleDetail(id int64) (*model.RoleDetail, error) {
	role, err := s.roleRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	perms, err := s.permRepo.GetByRoleID(id)
	if err != nil {
		return nil, err
	}
	return &model.RoleDetail{
		ID:          role.ID,
		Name:        role.Name,
		Type:        role.Type,
		TenantID:    role.TenantID,
		Permissions: perms,
		CreatedAt:   role.CreatedAt,
	}, nil
}

func (s *RoleService) ListByTenant(tenantID int64) ([]model.Role, error) {
	return s.roleRepo.ListByTenant(tenantID)
}

func (s *RoleService) GetTenantSummary(tenantID int64) (*model.TenantRoleSummary, error) {
	return s.tenantRepo.GetRoleSummary(tenantID)
}

func (s *RoleService) ListRoles(page, pageSize int) ([]model.Role, map[string]interface{}, error) {
	if !util.IsValidPageSize(pageSize) {
		pageSize = 20
	}
	roles, err := s.roleRepo.List()
	if err != nil {
		return nil, nil, err
	}
	total := int64(len(roles))
	start := (page - 1) * pageSize
	end := start + pageSize
	if start >= len(roles) {
		return []model.Role{}, util.BuildPaginationMeta(total, page, pageSize), nil
	}
	if end > len(roles) {
		end = len(roles)
	}
	meta := util.BuildPaginationMeta(total, page, pageSize)
	return roles[start:end], meta, nil
}
