package util

import (
	"fmt"
)

var AllowedDocumentRoles = map[string]bool{
	"admin":  true,
	"editor": true,
	"viewer": true,
}

var AllowedOperationsForRole = map[string]map[string]bool{
	"admin":  {"archive": true, "version": true, "delete": true},
	"editor": {"archive": true, "version": true},
	"viewer": {},
}

func CheckDocumentPermission(role, operation string) error {
	if !AllowedDocumentRoles[role] {
		return fmt.Errorf("未知角色: %s", role)
	}
	ops, ok := AllowedOperationsForRole[role]
	if !ok || !ops[operation] {
		return fmt.Errorf("角色 %s 无权执行操作: %s", role, operation)
	}
	return nil
}
