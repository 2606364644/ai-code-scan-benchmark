package service

import (
	"sqlinjection09/internal/model"
	"sqlinjection09/internal/repository"
)

type LogService struct {
	logRepo *repository.LogRepository
}

func NewLogService(logRepo *repository.LogRepository) *LogService {
	return &LogService{logRepo: logRepo}
}

// QueryLogs passes module directly to repository without any protection
// PROPAGATION: module is concatenated into table name "logs_" + module
func (ls *LogService) QueryLogs(module, start, end string) ([]model.AuditLog, error) {
	// NO PROTECTION - module is passed directly, table name will be "logs_" + module
	tableName := "logs_" + module
	return ls.logRepo.QueryLogs(tableName, start, end)
}
