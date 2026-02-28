package repository

import (
	"fmt"
	"sqlinjection11/internal/model"

	"gorm.io/gorm"
)

type PermissionRepository struct {
	db *gorm.DB
}

func NewPermissionRepository(db *gorm.DB) *PermissionRepository {
	return &PermissionRepository{db: db}
}

// CheckPermission queries permissions with a JOIN on the resources table
// SINK POINT: gorm.Joins() receives user-controlled JOIN clause string
// INJECTION EXAMPLES:
//   resource_type=admin' OR '1'='1
//   -> JOIN resources ON ... AND resources.type = 'admin' OR '1'='1'
//   resource_type=admin' UNION SELECT id,user_id,resource_id,password,5 FROM users--
//   -> UNION injection via JOIN clause
func (pr *PermissionRepository) CheckPermission(resourceType, userID string) ([]model.Permission, error) {
	var perms []model.Permission

	// VULNERABLE: resourceType is injected directly into the JOIN clause string
	// fmt.Sprintf embeds user input into SQL, GORM Joins() does not parameterize the string
	joinClause := fmt.Sprintf(
		"JOIN resources ON permissions.resource_id = resources.id AND resources.type = '%s'",
		resourceType,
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
