package util

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/example/golang-path-traversal-1/internal/app/model"
)

func SafeJoinTemplatePath(fileName string) (string, error) {
	cleanName := filepath.Clean(fileName)

	if strings.Contains(cleanName, "..") {
		return "", fmt.Errorf("文件名不能包含路径穿越序列")
	}
	if strings.ContainsAny(cleanName, "/\\") {
		return "", fmt.Errorf("文件名不能包含路径分隔符")
	}

	fullPath := filepath.Join(model.TemplateRootDir, cleanName)
	cleanFull := filepath.Clean(fullPath)

	if !strings.HasPrefix(cleanFull, model.TemplateRootDir+string(filepath.Separator)) &&
		cleanFull != model.TemplateRootDir {
		return "", fmt.Errorf("文件路径超出允许的根目录")
	}

	return cleanFull, nil
}

func ValidateTemplateFileName(fileName string) error {
	if strings.TrimSpace(fileName) == "" {
		return fmt.Errorf("文件名不能为空")
	}
	if len(fileName) > 256 {
		return fmt.Errorf("文件名超过最大长度")
	}

	ext := strings.ToLower(filepath.Ext(fileName))
	if !model.AllowedTemplateExtensions[ext] {
		return fmt.Errorf("不支持的文件类型: %s", ext)
	}

	baseName := strings.TrimSuffix(fileName, filepath.Ext(fileName))
	for _, ch := range baseName {
		if !isAllowedFileNameChar(ch) {
			return fmt.Errorf("文件名包含非法字符: %c", ch)
		}
	}

	return nil
}

func isAllowedFileNameChar(ch rune) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') ||
		(ch >= '0' && ch <= '9') || ch == '-' || ch == '_' || ch == '.'
}

func ValidateTemplateCategory(category string) error {
	if !model.AllowedTemplateCategories[strings.ToLower(category)] {
		return fmt.Errorf("不支持的模板类别: %s", category)
	}
	return nil
}

func SanitizeTenantID(tenantID string) string {
	tenantID = strings.TrimSpace(tenantID)
	var sb strings.Builder
	for _, ch := range tenantID {
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '-' || ch == '_' {
			sb.WriteRune(ch)
		}
	}
	return sb.String()
}

func GetTemplateContentType(fileName string) string {
	ext := strings.ToLower(filepath.Ext(fileName))
	switch ext {
	case ".html":
		return "text/html"
	case ".txt":
		return "text/plain"
	case ".md":
		return "text/markdown"
	case ".pdf":
		return "application/pdf"
	default:
		return "application/octet-stream"
	}
}

func IsValidTemplateStatus(status string) bool {
	validStatuses := map[string]bool{
		model.TemplateStatusActive:   true,
		model.TemplateStatusInactive: true,
		model.TemplateStatusDraft:    true,
	}
	return validStatuses[status]
}
