package service

import (
	"errors"
	"sqlinjection12/internal/model"
	"sqlinjection12/internal/repository"
	"strconv"
	"strings"
)

type PermissionService struct {
	permRepo *repository.PermissionRepository
}

func NewPermissionService(permRepo *repository.PermissionRepository) *PermissionService {
	return &PermissionService{permRepo: permRepo}
}

// isValidExtraCondition checks that extra_condition starts with an allowed condition prefix
// FLAW: HasPrefix only validates the beginning of the string
// BYPASS: "status = 'active' AND SLEEP(5)--" starts with "status =" and passes this check
func isValidExtraCondition(condition string) bool {
	if len(condition) > 100 {
		return false
	}
	lower := strings.ToLower(strings.TrimSpace(condition))
	// BYPASSABLE: only checks prefix, not full expression
	allowedPrefixes := []string{"status =", "type =", "level =", "active ="}
	for _, prefix := range allowedPrefixes {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}

// CheckPermission validates both parameters with asymmetric strength
// resource_id: strconv.Atoi integer conversion (SAFE)
// extra_condition: HasPrefix prefix whitelist (BYPASSABLE)
// PROPAGATION: extra_condition can contain injection content after passing the weak check
func (ps *PermissionService) CheckPermission(resourceID, userID, extraCondition string) ([]model.Permission, error) {
	// SAFE validation: strconv.Atoi forces pure integer
	rid, err := strconv.Atoi(resourceID)
	if err != nil {
		return nil, errors.New("invalid resource_id: must be a valid integer")
	}

	// BYPASSABLE validation: HasPrefix allows appending content after valid prefix
	if extraCondition != "" && !isValidExtraCondition(extraCondition) {
		return nil, errors.New("invalid extra_condition: must start with an allowed condition prefix")
	}

	// resource_id is safe (integer), but extra_condition bypasses HasPrefix check
	return ps.permRepo.CheckPermission(rid, userID, extraCondition)
}
