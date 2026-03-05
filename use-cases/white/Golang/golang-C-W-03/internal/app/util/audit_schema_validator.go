package util

import (
	"fmt"
	"strings"

	"github.com/example/golang-path-traversal-3/internal/app/model"
)

func ValidateAuditOperationRequest(tenantID, operation string, jobID uint) error {
	if strings.TrimSpace(tenantID) == "" {
		return fmt.Errorf("tenant_id 不能为空")
	}
	if strings.TrimSpace(operation) == "" {
		return fmt.Errorf("operation 不能为空")
	}
	if !model.AllowedAuditOperations[operation] {
		return fmt.Errorf("不支持的操作类型: %s，允许: export/summarize", operation)
	}
	if jobID == 0 {
		return fmt.Errorf("job_id 必须大于 0")
	}
	return nil
}

func ValidateCreateReportRequest(req *model.CreateReportRequest) error {
	if err := ValidateReportTitle(req.Title); err != nil {
		return err
	}
	if req.Format != "" {
		if err := ValidateReportFormat(req.Format); err != nil {
			return err
		}
	}
	return nil
}

func ValidateScheduleInterval(interval string) error {
	if interval == "" {
		return nil
	}
	if !model.AllowedScheduleIntervals[strings.ToLower(interval)] {
		return fmt.Errorf("不支持的调度间隔: %s，允许: daily/weekly", interval)
	}
	return nil
}

func ValidateScheduleLogDir(logDir string) error {
	return ValidateLogDir(logDir)
}
