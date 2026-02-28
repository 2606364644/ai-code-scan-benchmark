package service

import (
	"sqlinjection11/internal/model"
	"sqlinjection11/internal/repository"
)

type PermissionService struct {
	permRepo *repository.PermissionRepository
}

func NewPermissionService(permRepo *repository.PermissionRepository) *PermissionService {
	return &PermissionService{permRepo: permRepo}
}

// CheckPermission passes resource_type directly to repository without any protection
// PROPAGATION: no filtering or validation applied
func (ps *PermissionService) CheckPermission(resourceType, userID string) ([]model.Permission, error) {
	// NO PROTECTION - resourceType is passed directly to repository
	return ps.permRepo.CheckPermission(resourceType, userID)
}
