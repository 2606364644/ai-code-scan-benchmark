package repository

import (
	"fmt"
	"sqlinjection12/internal/model"

	"gorm.io/gorm"
)

type PermissionRepository struct {
	db *gorm.DB
}

func NewPermissionRepository(db *gorm.DB) *PermissionRepository {
	return &PermissionRepository{db: db}
}

// CheckPermission queries permissions with a JOIN that includes an extra condition
// SINK POINT: gorm.Joins() receives JOIN clause with user-controlled extra_condition
// resource_id is safe (integer converted by strconv.Atoi), but extra_condition can be injected:
//   extra_condition = "status = 'active' AND SLEEP(5)--"
//   -> starts with "status =", passes HasPrefix check
//   -> joins clause: "JOIN resources ON permissions.resource_id = 5 AND status = 'active' AND SLEEP(5)--"
func (pr *PermissionRepository) CheckPermission(resourceID int, userID, extraCondition string) ([]model.Permission, error) {
	var perms []model.Permission

	// resource_id is safe (int type), but extra_condition still contains user input
	conditionPart := ""
	if extraCondition != "" {
		conditionPart = " AND " + extraCondition
	}

	// VULNERABLE: extra_condition is appended directly without parameterization
	joinClause := fmt.Sprintf(
		"JOIN resources ON permissions.resource_id = %d%s",
		resourceID, conditionPart,
	)

	query := pr.db.Joins(joinClause)

	if userID != "" {
		query = query.Where("permissions.user_id = ?", userID)
	}

	if err := query.Find(&perms).Error; err != nil {
		return nil, err
	}

	return perms, nil
}
