package util

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/example/golang-rce-3/internal/app/model"
)

func SanitizeFileName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", fmt.Errorf("文件名不能为空")
	}
	if len(name) > model.MaxFileNameLength {
		return "", fmt.Errorf("文件名超过最大长度 %d", model.MaxFileNameLength)
	}

	if strings.Contains(name, "..") {
		return "", fmt.Errorf("文件名不能包含 ..")
	}
	if strings.ContainsAny(name, "/\\") {
		return "", fmt.Errorf("文件名不能包含路径分隔符")
	}

	for _, ch := range name {
		if !strings.ContainsRune(model.AllowedFileNameChars, ch) {
			return "", fmt.Errorf("文件名包含非法字符: %c", ch)
		}
	}

	return name, nil
}

func ValidateFileNames(names []string) ([]string, error) {
	if len(names) == 0 {
		return nil, fmt.Errorf("文件列表不能为空")
	}
	if len(names) > model.MaxFilesPerArchive {
		return nil, fmt.Errorf("文件数量超过限制 %d", model.MaxFilesPerArchive)
	}

	cleaned := make([]string, 0, len(names))
	seen := make(map[string]bool)
	for _, name := range names {
		clean, err := SanitizeFileName(name)
		if err != nil {
			return nil, err
		}
		if seen[clean] {
			continue
		}
		seen[clean] = true
		cleaned = append(cleaned, clean)
	}
	return cleaned, nil
}

func ValidateArchiveFormat(format string) error {
	if !model.AllowedArchiveFormats[strings.ToLower(format)] {
		return fmt.Errorf("不支持的归档格式: %s", format)
	}
	return nil
}

func BuildArchiveOutputPath(baseDir, jobID, format string) string {
	safeFmt := strings.ReplaceAll(format, ".", "_")
	return filepath.Join(baseDir, fmt.Sprintf("archive_%s.%s", jobID, safeFmt))
}

func BuildArchiveCommand(sourceDir, outputPath string, fileNames []string, format string) ([]string, error) {
	cleanDir := filepath.Clean(sourceDir)
	if strings.Contains(cleanDir, "..") {
		return nil, fmt.Errorf("非法的源目录路径")
	}

	// 使用 find 列出目录内文件，不带 -exec 参数，避免参数注入
	cmd := []string{"/usr/bin/find", cleanDir, "-maxdepth", "1", "-type", "f"}
	return cmd, nil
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

func ClampFileCount(n int) int {
	if n <= 0 {
		return 0
	}
	if n > model.MaxFilesPerArchive {
		return model.MaxFilesPerArchive
	}
	return n
}
