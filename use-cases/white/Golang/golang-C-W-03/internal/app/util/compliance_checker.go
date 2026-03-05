package util

import (
	"fmt"
	"strings"

	"github.com/example/golang-path-traversal-3/internal/app/model"
)

type ComplianceRule struct {
	ID          string
	Description string
	Severity    string
}

var BuiltinComplianceRules = []ComplianceRule{
	{ID: "AUDIT-001", Description: "日志文件需在允许目录内", Severity: "high"},
	{ID: "AUDIT-002", Description: "日志文件大小不超过 100MB", Severity: "medium"},
	{ID: "AUDIT-003", Description: "日志文件扩展名须为允许类型", Severity: "high"},
	{ID: "AUDIT-004", Description: "导出任务须有操作员 ID", Severity: "low"},
	{ID: "AUDIT-005", Description: "导出文件须设置过期时间", Severity: "medium"},
}

func CheckExportJobCompliance(job *model.LogExportJob) []string {
	var violations []string

	if !IsPathInAllowedDir(job.LogDir) {
		violations = append(violations, "AUDIT-001: 日志目录不合规")
	}
	if job.FileSizeBytes > model.MaxLogFileSizeBytes {
		violations = append(violations, "AUDIT-002: 文件大小超限")
	}
	ext := strings.ToLower(getFileExt(job.LogFileName))
	if !model.AllowedLogExtensions[ext] {
		violations = append(violations, "AUDIT-003: 文件类型不合规")
	}
	if strings.TrimSpace(job.OperatorID) == "" {
		violations = append(violations, "AUDIT-004: 缺少操作员 ID")
	}
	if job.ExpiresAt == nil {
		violations = append(violations, "AUDIT-005: 未设置过期时间")
	}

	return violations
}

func GetComplianceLevel(violations []string) string {
	switch {
	case len(violations) == 0:
		return "compliant"
	case len(violations) <= 2:
		return "warning"
	default:
		return "non-compliant"
	}
}

func FormatComplianceReport(violations []string) string {
	if len(violations) == 0 {
		return "合规检查通过，无违规项"
	}
	return fmt.Sprintf("发现 %d 项违规:\n%s", len(violations), strings.Join(violations, "\n"))
}

func getFileExt(fileName string) string {
	idx := strings.LastIndex(fileName, ".")
	if idx < 0 {
		return ""
	}
	return fileName[idx:]
}
