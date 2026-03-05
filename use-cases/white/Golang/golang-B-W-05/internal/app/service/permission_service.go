package service

import (
	"fmt"

	"github.com/example/golang-rce-5/internal/app/util"
)

type PermissionService struct{}

func NewPermissionService() *PermissionService {
	return &PermissionService{}
}

func (s *PermissionService) CheckPermission(role, operation string) error {
	if err := util.CheckDocumentPermission(role, operation); err != nil {
		return fmt.Errorf("权限不足: %w", err)
	}
	return nil
}

func (s *PermissionService) GetAllowedOperations(role string) []string {
	ops, ok := util.AllowedOperationsForRole[role]
	if !ok {
		return []string{}
	}
	result := make([]string, 0, len(ops))
	for op := range ops {
		result = append(result, op)
	}
	return result
}
