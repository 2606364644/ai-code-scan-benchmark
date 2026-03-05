package util

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/example/golang-path-traversal-3/internal/app/model"
)

func ResolveLogFilePath(logDir, logFileName string) (string, error) {
	if err := ValidateLogDir(logDir); err != nil {
		return "", err
	}

	if err := ValidateLogFileName(logFileName); err != nil {
		return "", err
	}

	rawPath := filepath.Join(logDir, logFileName)

	realPath, err := filepath.EvalSymlinks(rawPath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("日志文件不存在: %s", logFileName)
		}
		return "", fmt.Errorf("解析文件路径失败: %v", err)
	}

	if !IsPathInAllowedDir(realPath) {
		return "", fmt.Errorf("文件路径超出允许的日志目录范围")
	}

	return realPath, nil
}

func ValidateLogDir(logDir string) error {
	if logDir == "" {
		return fmt.Errorf("日志目录不能为空")
	}
	cleanDir := filepath.Clean(logDir)
	for _, allowed := range model.AllowedLogDirs {
		if cleanDir == allowed {
			return nil
		}
	}
	return fmt.Errorf("日志目录不在允许列表中: %s", logDir)
}

func ValidateLogFileName(fileName string) error {
	fileName = strings.TrimSpace(fileName)
	if fileName == "" {
		return fmt.Errorf("日志文件名不能为空")
	}
	if strings.Contains(fileName, "/") || strings.Contains(fileName, "\\") {
		return fmt.Errorf("日志文件名不能包含路径分隔符")
	}
	if strings.Contains(fileName, "..") {
		return fmt.Errorf("日志文件名不能包含 ..")
	}

	ext := strings.ToLower(filepath.Ext(fileName))
	if !model.AllowedLogExtensions[ext] {
		return fmt.Errorf("不支持的日志文件类型: %s", ext)
	}

	return nil
}

func IsPathInAllowedDir(realPath string) bool {
	for _, allowedDir := range model.AllowedLogDirs {
		prefix := allowedDir + string(filepath.Separator)
		if strings.HasPrefix(realPath, prefix) || realPath == allowedDir {
			return true
		}
	}
	return false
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

func ListLogFiles(logDir string) ([]string, error) {
	if err := ValidateLogDir(logDir); err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(logDir)
	if err != nil {
		return nil, fmt.Errorf("读取日志目录失败: %v", err)
	}

	var files []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		ext := strings.ToLower(filepath.Ext(name))
		if model.AllowedLogExtensions[ext] {
			files = append(files, name)
		}
	}
	return files, nil
}

func FormatFileSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
