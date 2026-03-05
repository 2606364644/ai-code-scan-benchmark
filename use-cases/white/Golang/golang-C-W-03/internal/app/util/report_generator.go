package util

import (
	"fmt"
	"strings"
	"time"

	"github.com/example/golang-path-traversal-3/internal/app/model"
)

func BuildReportSummary(job *model.LogExportJob) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("审计报告\n"))
	sb.WriteString(fmt.Sprintf("生成时间: %s\n", time.Now().Format("2006-01-02 15:04:05")))
	sb.WriteString(fmt.Sprintf("租户 ID: %s\n", job.TenantID))
	sb.WriteString(fmt.Sprintf("日志目录: %s\n", job.LogDir))
	sb.WriteString(fmt.Sprintf("文件名称: %s\n", job.LogFileName))
	sb.WriteString(fmt.Sprintf("文件大小: %s\n", FormatFileSize(job.FileSizeBytes)))
	sb.WriteString(fmt.Sprintf("导出状态: %s\n", job.Status))
	if job.ExpiresAt != nil {
		sb.WriteString(fmt.Sprintf("过期时间: %s\n", job.ExpiresAt.Format("2006-01-02 15:04:05")))
	}
	return sb.String()
}

func BuildReportOutputPath(outputDir string, reportID uint, format string) string {
	ext := strings.ToLower(format)
	if ext == "" {
		ext = model.ReportFormatPDF
	}
	return fmt.Sprintf("%s/report_%d.%s", outputDir, reportID, ext)
}

func ValidateReportTitle(title string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return fmt.Errorf("报告标题不能为空")
	}
	if len(title) > 256 {
		return fmt.Errorf("报告标题过长，最多 256 个字符")
	}
	return nil
}

func ValidateReportFormat(format string) error {
	if format == "" {
		return nil
	}
	if !model.AllowedReportFormats[strings.ToLower(format)] {
		return fmt.Errorf("不支持的报告格式: %s，允许: pdf/html/csv", format)
	}
	return nil
}
