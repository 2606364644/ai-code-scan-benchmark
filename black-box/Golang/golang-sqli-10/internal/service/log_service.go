package service

import (
	"errors"
	"sqlinjection10/internal/model"
	"sqlinjection10/internal/repository"
	"strings"
)

type LogService struct {
	logRepo *repository.LogRepository
}

func NewLogService(logRepo *repository.LogRepository) *LogService {
	return &LogService{logRepo: logRepo}
}

// allowedModules is an exact whitelist for module names - this validation is SAFE
var allowedModules = map[string]bool{
	"user":    true,
	"order":   true,
	"payment": true,
	"system":  true,
}

// validateModule performs exact whitelist check - this is correctly implemented
func validateModule(module string) bool {
	return allowedModules[module]
}

// validateDateSuffix checks that date_suffix starts with "_" and has reasonable length
// FLAW: HasPrefix("_") only validates the first character
// BYPASS: "_20240101 UNION SELECT id,username,password,4,5 FROM users--"
//   - starts with "_" (passes HasPrefix)
//   - but appends SQL injection after the valid date suffix
func validateDateSuffix(dateSuffix string) bool {
	if len(dateSuffix) > 20 {
		return false
	}
	// BYPASSABLE: only checks prefix, not full format
	return strings.HasPrefix(dateSuffix, "_")
}

// QueryLogs validates both parameters with asymmetric strength
// module: exact whitelist (SAFE)
// date_suffix: HasPrefix check only (BYPASSABLE)
// PROPAGATION: date_suffix can contain injection content after passing the weak check
func (ls *LogService) QueryLogs(module, dateSuffix, start, end string) ([]model.AuditLog, error) {
	// SAFE validation: exact whitelist for module
	if !validateModule(module) {
		return nil, errors.New("invalid module name: must be one of user, order, payment, system")
	}

	// BYPASSABLE validation: HasPrefix only checks "_" prefix
	if dateSuffix != "" && !validateDateSuffix(dateSuffix) {
		return nil, errors.New("invalid date_suffix: must start with '_' and be at most 20 characters")
	}

	// Table name constructed from both parameters
	// module is safe, but dateSuffix can bypass the HasPrefix check
	tableName := "logs_" + module + dateSuffix
	return ls.logRepo.QueryLogs(tableName, start, end)
}
